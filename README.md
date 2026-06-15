# ai-node-doctor

`ai-node-doctor` is an MVP v1.0 AI infrastructure readiness advisor.

It is deterministic-first: the scanner, optimizer, validator, capacity estimator, role classifier, score engine, use-case matrix, and upgrade engine produce structured results. The optional LLM advisor receives only that JSON and is used for decision-oriented explanation, not system discovery.

## What It Is

- Read-only Linux/macOS node scanner.
- AI readiness and role suitability advisor.
- Local AI vs production AI decision tool.
- Kubernetes GPU worker readiness checker.
- LLM capacity and heuristic performance estimator.
- Upgrade path generator for local AI, production inference, Kubernetes GPU, fine-tuning, cost-effective cloud, and benchmark-lab goals.

## What It Does Not Do

- No auto-install.
- No system changes.
- No destructive commands.
- No benchmark command yet. Benchmarking is planned.
- No LLM-based hardware discovery.

## Platform Behavior

### macOS Apple Silicon

Apple Silicon is modeled as unified memory shared with system RAM, not as `0 GiB VRAM`.

Typical M2 Max 32 GiB outcome:

```text
Best role: local-ai-workstation
Local AI score: excellent
Kubernetes GPU worker score: unsuitable
Production inference score: weak
Main blocker: no CUDA
```

Good fits:
- local chatbot
- RAG development
- AI coding assistant
- agent workflows
- local API prototyping

Not a fit:
- production Kubernetes GPU worker
- CUDA production serving
- large-model fine-tuning

### Linux NVIDIA

Linux with NVIDIA CUDA-capable GPUs is the main production AI infrastructure path. For production Kubernetes GPU serving, the tool expects a real Linux CRI/containerd path, NVIDIA container tooling, and Kubernetes GPU components such as the GPU Operator or device plugin.

Docker Desktop is local development tooling and is not classified as a production Kubernetes node runtime.

## Build And Test

```sh
make build
make test
go vet ./...
```

## Scan

```sh
ai-node-doctor scan
ai-node-doctor scan --output node.json
```

## Analyze

```sh
ai-node-doctor analyze --role ai-inference-node --goal local-ai --output report.md
ai-node-doctor analyze --role gpu-worker --goal kubernetes-gpu --format json
```

Goals:
- `local-ai`
- `production-inference`
- `kubernetes-gpu`
- `fine-tuning`
- `cost-effective-cloud`
- `benchmark-lab`

The analyze pipeline runs:

```text
scan -> optimize -> validate -> capacity -> classify -> score -> usecase -> upgrade -> advisor optional
```

## Reports From Existing Inventory

```sh
ai-node-doctor report --input examples/m2-max-node.json --role ai-inference-node --goal local-ai --output examples/m2-max-report.md
ai-node-doctor report --input examples/linux-nvidia-node.json --role gpu-worker --goal kubernetes-gpu --output examples/linux-nvidia-gpu-worker-report.md
```

## LLM Advisor

OpenAI-compatible:

```sh
export OPENAI_API_KEY=...
ai-node-doctor analyze --ai --advisor-provider openai --advisor-model gpt-4.1
```

Ollama:

```sh
ollama pull llama3.1
ai-node-doctor report --input examples/m2-max-node.json --ai --advisor-provider ollama --advisor-model llama3.1
```

Dry-run the advisor prompt:

```sh
ai-node-doctor report --input examples/m2-max-node.json --dry-run-prompt
```

The advisor is instructed to answer:
- Should this machine run production AI infrastructure?
- What is the best role?
- What should change or be bought next?
- What is the highest-value next step?

It must not recommend Linux kernel parameters on macOS, CUDA on Apple Silicon, GPU Operator for Apple Silicon, or Docker Desktop as a production Kubernetes runtime.
