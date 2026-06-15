package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/ai-node-doctor/ai-node-doctor/internal/advisor"
	"github.com/ai-node-doctor/ai-node-doctor/internal/capacity"
	"github.com/ai-node-doctor/ai-node-doctor/internal/classifier"
	"github.com/ai-node-doctor/ai-node-doctor/internal/collect"
	"github.com/ai-node-doctor/ai-node-doctor/internal/optimizer"
	"github.com/ai-node-doctor/ai-node-doctor/internal/report"
	"github.com/ai-node-doctor/ai-node-doctor/internal/score"
	"github.com/ai-node-doctor/ai-node-doctor/internal/upgrade"
	"github.com/ai-node-doctor/ai-node-doctor/internal/usecase"
	"github.com/ai-node-doctor/ai-node-doctor/internal/validate"
	"github.com/spf13/cobra"
)

type commonFlags struct {
	input           string
	output          string
	role            string
	format          string
	ai              bool
	advisorProvider string
	advisorModel    string
	openAIBaseURL   string
	dryRunPrompt    bool
	goal            string
}

func NewRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ai-node-doctor",
		Short: "AI-powered Kubernetes GPU node optimizer for AI infrastructure",
	}
	cmd.AddCommand(scanCommand(), optimizeCommand(), validateCommand(), capacityCommand(), analyzeCommand(), reportCommand())
	return cmd
}

func scanCommand() *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "scan",
		Short: "Collect read-only system inventory",
		RunE: func(cmd *cobra.Command, args []string) error {
			inv, err := collect.Collect()
			if err != nil {
				return err
			}
			return writeJSON(inv, output)
		},
	}
	cmd.Flags().StringVarP(&output, "output", "o", "", "write JSON to file")
	return cmd
}

func optimizeCommand() *cobra.Command {
	var f commonFlags
	cmd := &cobra.Command{
		Use:   "optimize",
		Short: "Generate deterministic optimization recommendations",
		RunE: func(cmd *cobra.Command, args []string) error {
			inv, err := loadInventory(f.input)
			if err != nil {
				return err
			}
			return writeJSON(optimizer.Optimize(inv, f.role), f.output)
		},
	}
	addInputRoleOutput(cmd, &f)
	return cmd
}

func validateCommand() *cobra.Command {
	var f commonFlags
	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate a node inventory for a role",
		RunE: func(cmd *cobra.Command, args []string) error {
			inv, err := loadInventory(f.input)
			if err != nil {
				return err
			}
			return writeJSON(validate.Validate(inv, f.role), f.output)
		},
	}
	addInputRoleOutput(cmd, &f)
	return cmd
}

func capacityCommand() *cobra.Command {
	var f commonFlags
	cmd := &cobra.Command{
		Use:   "capacity",
		Short: "Estimate LLM model classes that can run",
		RunE: func(cmd *cobra.Command, args []string) error {
			inv, err := loadInventory(f.input)
			if err != nil {
				return err
			}
			return writeJSON(capacity.Estimate(inv), f.output)
		},
	}
	cmd.Flags().StringVarP(&f.input, "input", "i", "", "input scan JSON")
	cmd.MarkFlagRequired("input")
	cmd.Flags().StringVarP(&f.output, "output", "o", "", "write JSON to file")
	return cmd
}

func analyzeCommand() *cobra.Command {
	var f commonFlags
	cmd := &cobra.Command{
		Use:   "analyze",
		Short: "Run scan, optimize, validate, capacity, and report",
		RunE: func(cmd *cobra.Command, args []string) error {
			inv, err := collect.Collect()
			if err != nil {
				return err
			}
			return runReport(inv, f)
		},
	}
	addReportFlags(cmd, &f, false)
	return cmd
}

func reportCommand() *cobra.Command {
	var f commonFlags
	cmd := &cobra.Command{
		Use:   "report",
		Short: "Generate a Markdown or JSON report from scan JSON",
		RunE: func(cmd *cobra.Command, args []string) error {
			inv, err := loadInventory(f.input)
			if err != nil {
				return err
			}
			return runReport(inv, f)
		},
	}
	addReportFlags(cmd, &f, true)
	return cmd
}

func addInputRoleOutput(cmd *cobra.Command, f *commonFlags) {
	cmd.Flags().StringVarP(&f.input, "input", "i", "", "input scan JSON")
	cmd.MarkFlagRequired("input")
	cmd.Flags().StringVar(&f.role, "role", optimizer.RoleGPUWorker, "role: gpu-worker, control-plane, ai-inference-node")
	cmd.Flags().StringVarP(&f.output, "output", "o", "", "write JSON to file")
}

func addReportFlags(cmd *cobra.Command, f *commonFlags, needsInput bool) {
	if needsInput {
		cmd.Flags().StringVarP(&f.input, "input", "i", "", "input scan JSON")
		cmd.MarkFlagRequired("input")
	}
	cmd.Flags().StringVar(&f.role, "role", optimizer.RoleGPUWorker, "role: gpu-worker, control-plane, ai-inference-node")
	cmd.Flags().BoolVar(&f.ai, "ai", false, "enable LLM advisor")
	cmd.Flags().StringVar(&f.advisorProvider, "advisor-provider", "openai", "advisor provider: openai or ollama")
	cmd.Flags().StringVar(&f.advisorModel, "advisor-model", "", "advisor model")
	cmd.Flags().StringVar(&f.openAIBaseURL, "openai-base-url", "", "OpenAI-compatible base URL")
	cmd.Flags().BoolVar(&f.dryRunPrompt, "dry-run-prompt", false, "print advisor prompt without calling provider")
	cmd.Flags().StringVar(&f.goal, "goal", "", "upgrade goal: local-ai, production-inference, kubernetes-gpu, fine-tuning, cost-effective-cloud, benchmark-lab")
	cmd.Flags().StringVarP(&f.output, "output", "o", "", "write report to file")
	cmd.Flags().StringVar(&f.format, "format", "markdown", "format: markdown or json")
}

func runReport(inv collect.SystemInventory, f commonFlags) error {
	opt := optimizer.Optimize(inv, f.role)
	val := validate.Validate(inv, f.role)
	capRes := capacity.Estimate(inv)
	classRes := classifier.Classify(inv)
	scoreRes := score.Calculate(inv)
	usecaseRes := usecase.Evaluate(inv)
	upgradeRes := upgrade.Recommend(inv, goalOrRole(f.goal, f.role))
	full := report.FullReport{Role: f.role, Inventory: inv, Optimization: opt, Validation: val, Capacity: capRes, Classification: classRes, Score: scoreRes, UseCase: usecaseRes, Upgrade: upgradeRes}
	advReq := advisor.AdvisorRequest{Role: f.role, Scan: inv, Optimization: opt, Validation: val, Capacity: capRes, Classification: classRes, Score: scoreRes, UseCase: usecaseRes, Upgrade: upgradeRes}
	if f.dryRunPrompt {
		p, err := advisor.BuildPrompt(advReq)
		if err != nil {
			return err
		}
		return writeBytes([]byte(p+"\n"), f.output)
	}
	if f.ai {
		client, err := advisor.New(advisor.Options{Provider: f.advisorProvider, Model: f.advisorModel, OpenAIBaseURL: f.openAIBaseURL})
		resp := advisor.AdvisorResponse{Provider: f.advisorProvider, Model: f.advisorModel}
		if err != nil {
			resp.Error = err.Error()
		} else if got, err := client.Advise(advReq); err != nil {
			resp = got
			resp.Error = err.Error()
		} else {
			resp = got
		}
		full.Advisor = &resp
	}
	if f.format == "json" {
		b, err := report.JSON(full)
		if err != nil {
			return err
		}
		return writeBytes(append(b, '\n'), f.output)
	}
	if f.format != "" && f.format != "markdown" {
		return fmt.Errorf("unsupported format %q", f.format)
	}
	return writeBytes([]byte(report.Markdown(full)), f.output)
}

func goalOrRole(goal, role string) string {
	if goal != "" {
		return goal
	}
	switch role {
	case optimizer.RoleGPUWorker:
		return "kubernetes-gpu"
	case optimizer.RoleControlPlane:
		return "benchmark-lab"
	case optimizer.RoleAIInferenceNode:
		return "production-inference"
	default:
		return ""
	}
}

func loadInventory(path string) (collect.SystemInventory, error) {
	var inv collect.SystemInventory
	if path == "" {
		return inv, fmt.Errorf("--input is required")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return inv, err
	}
	if err := json.Unmarshal(b, &inv); err != nil {
		return inv, err
	}
	return inv, nil
}

func writeJSON(v any, output string) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeBytes(append(b, '\n'), output)
}

func writeBytes(b []byte, output string) error {
	if output == "" {
		_, err := os.Stdout.Write(b)
		return err
	}
	return os.WriteFile(output, b, 0644)
}
