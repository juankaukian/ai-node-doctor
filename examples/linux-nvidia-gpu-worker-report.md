# AI Node Doctor Report

## Executive Summary

- Best role: local-ai-workstation
- Overall AI readiness: 90/100 (excellent)
- Main blocker: Confirm driver, CUDA, container toolkit, and Kubernetes GPU components are aligned.
- Highest-value next step: Harden the NVIDIA runtime and Kubernetes GPU path before buying more hardware.
- Should this run production AI infrastructure?: conditional yes, after runtime, security, and operational validation

## AI Readiness Breakdown

| Category | Score | Level | Explanation |
|---|---:|---|---|
| Compute | 90 | excellent | CPU core/thread count supports orchestration, local development, and CPU-side model work. |
| Memory | 95 | excellent | System memory available for inference overhead, CPU fallback, and platform services. |
| Accelerator ecosystem | 92 | excellent | CUDA has the strongest production inference and Kubernetes GPU ecosystem. |
| Local inference | 90 | excellent | CUDA enables strong local and server inference runtime choices. |
| Kubernetes readiness | 88 | excellent | Linux NVIDIA can be a Kubernetes GPU worker when CRI and GPU components are installed. |
| Production inference | 88 | excellent | Linux NVIDIA is a strong production inference baseline. |
| Storage | 90 | excellent | Free disk capacity for models, containers, datasets, and logs. |

## Role Suitability

| Role | Score | Rating | Reason |
|---|---:|---|---|
| local-ai-workstation | 95 | excellent | Recommended. NVIDIA GPU with CUDA is strong for local and server inference. 32 GiB or more memory supports practical local model work. |
| ai-inference-node | 88 | excellent | CUDA GPU is suitable for inference runtimes. |
| kubernetes-control-plane-lab | 50 | possible | Can be used for local/lab Kubernetes control-plane testing. |
| kubernetes-control-plane-production | 65 | possible | Production control-plane prefers stable Linux, containerd, kubelet, and fast disk. |
| kubernetes-gpu-worker-lab | 75 | good | GPU worker lab suitability depends on accelerator and Kubernetes runtime support. |
| kubernetes-gpu-worker-production | 82 | good | Production GPU workers require Linux, production CRI, and schedulable GPU device plugins. |
| production-ai-inference-server | 88 | excellent | Linux NVIDIA node is suitable for production inference serving. |

## Use-Case Suitability

| Use Case | Score | Rating | Runtime | Reason |
|---|---:|---|---|---|
| local-chatbot | 90 | excellent | Ollama/vLLM | Excellent local chat and development platform. |
| rag-development | 88 | excellent | Ollama/vLLM + vector database | Excellent RAG development platform. |
| ai-coding-assistant | 88 | excellent | Ollama/vLLM | Excellent for coding assistant workloads. |
| agent-workflows | 82 | good | vLLM/Ollama | Good for agent workflow testing. |
| local-api-prototyping | 85 | excellent | vLLM/TGI/Ollama | Good API prototyping platform. |
| small-team-shared-inference | 78 | good | vLLM/TGI | Good for small shared inference if model fits VRAM. |
| production-multi-user-api | 74 | good | vLLM/TGI | Possible to good depending on GPU class and operational setup. |
| production-kubernetes-gpu-serving | 88 | excellent | Kubernetes + NVIDIA GPU Operator | Strong when Linux CRI and GPU components are present. |
| fine-tuning-small-models | 72 | good | CUDA training stack | Good for small fine-tuning jobs within VRAM. |
| fine-tuning-large-models | 35 | poor | multi-GPU NVIDIA training | Poor unless multiple large GPUs are available. |
| batch-inference | 80 | good | vLLM/TGI | Good for batch inference when model fits VRAM. |
| model-benchmarking | 86 | excellent | vLLM/TGI/llama.cpp | Excellent for CUDA production-style benchmarking. |

## AI Workload Capacity

| Model | Quant | Fit | Performance | Memory | Runtime | Recommended Use |
|---|---:|---|---|---:|---|---|
| 7B/8B | FP16 | yes (excellent) | excellent | 17.9 / 24.0 GiB | vLLM/TGI | single-node inference with vLLM, TGI, Ollama, or llama.cpp |
| 7B/8B | Q8 | yes (excellent) | excellent | 8.9 / 24.0 GiB | vLLM/Ollama/TGI | single-node inference with vLLM, TGI, Ollama, or llama.cpp |
| 7B/8B | Q4 | yes (excellent) | excellent | 4.5 / 24.0 GiB | vLLM/Ollama/TGI | single-node inference with vLLM, TGI, Ollama, or llama.cpp |
| 14B | FP16 | no (not recommended) | unusable | 31.3 / 24.0 GiB | vLLM/TGI | Use a smaller or more quantized model. |
| 14B | Q8 | yes (excellent) | excellent | 15.6 / 24.0 GiB | vLLM/Ollama/TGI | single-node inference with vLLM, TGI, Ollama, or llama.cpp |
| 14B | Q4 | yes (excellent) | excellent | 7.8 / 24.0 GiB | vLLM/Ollama/TGI | single-node inference with vLLM, TGI, Ollama, or llama.cpp |
| 32B | FP16 | no (not recommended) | unusable | 71.5 / 24.0 GiB | vLLM/TGI | Use a smaller or more quantized model. |
| 32B | Q8 | no (not recommended) | unusable | 35.8 / 24.0 GiB | vLLM/Ollama/TGI | Use a smaller or more quantized model. |
| 32B | Q4 | yes (excellent) | excellent | 17.9 / 24.0 GiB | vLLM/Ollama/TGI | single-node inference with vLLM, TGI, Ollama, or llama.cpp |
| 70B | FP16 | no (not recommended) | unusable | 156.5 / 24.0 GiB | vLLM/TGI | Use a smaller or more quantized model. |
| 70B | Q8 | no (not recommended) | unusable | 78.2 / 24.0 GiB | vLLM/Ollama/TGI | Use a smaller or more quantized model. |
| 70B | Q4 | no (not recommended) | unusable | 39.1 / 24.0 GiB | vLLM/Ollama/TGI | Use a smaller or more quantized model. |

## Detected Hardware

- OS: Ubuntu 24.04 LTS 24.04 (amd64), kernel 6.8.0
- CPU: GenuineIntel Intel Xeon, 16 cores / 32 threads
- Memory: 128.0 GiB total, 96.0 GiB available
- Memory pressure: Unknown
- Disk: 800.0 GiB free of 1024.0 GiB, NVMe: true
- GPU: NVIDIA RTX 4090-class GPU, count 1, dedicated VRAM 24.0 GiB, API CUDA, driver 550.54

## Platform and Kubernetes Suitability

- Current platform local AI: Excellent
- Current platform production Kubernetes node: Good
- Current platform production inference server: Good
- Recommended production platform: Linux + NVIDIA CUDA-capable GPU
- Disable swap.
- Reserve CPU and memory for system daemons.
- Device plugin: GPU device plugin is required for Kubernetes GPU scheduling.
- RuntimeClass: Configure an nvidia RuntimeClass for NVIDIA workloads.
- Node Feature Discovery: Install Node Feature Discovery.
- GPU Feature Discovery: Install GPU Feature Discovery for accelerator labels.

## GPU and Runtime Recommendations

- Runtime: containerd
- containerd is preferred for Kubernetes nodes.
- Docker and Podman are useful for development, but Kubernetes should use a CRI runtime.
- Driver: NVIDIA driver >= 550 for CUDA 12.x stacks
- Use CUDA >= 12.4 for modern inference stacks.
- GPU Operator: Use NVIDIA GPU Operator for Kubernetes; use NVIDIA device plugin if not using the operator.
- MIG: Use MIG only on supported datacenter GPUs such as A100/H100; do not expect MIG on consumer GPUs.
- Persistence mode: Enable persistence mode on dedicated NVIDIA GPU servers.

## Upgrade Recommendations

- No upgrade needed for: local chatbot
- No upgrade needed for: RAG development
- No upgrade needed for: AI coding assistant
- No upgrade needed for: model benchmarking within VRAM
- Bottleneck: Confirm driver, CUDA, container toolkit, and Kubernetes GPU components are aligned.
- Next best action: Harden the NVIDIA runtime and Kubernetes GPU path before buying more hardware.
- Operational hardening (high): The hardware path is strong; production readiness depends on operations. Expected improvement: Improves reliability and schedulability before scaling hardware.
- Cloud alternative: managed GPU instance: Use for overflow capacity and model benchmarking.

## Validation

| Check | Status | Message |
|---|---|---|
| supported-os | PASS | supported or reviewable OS detected |
| supported-architecture | PASS | supported CPU architecture |
| cgroups-v2 | PASS | cgroups v2 detected |
| swap-disabled | PASS | swap disabled |
| kernel-version | PASS | kernel version detected |
| container-runtime | PASS | containerd (containerd 1.7) with CRI detected with production-oriented containerd path |
| kubelet | PASS | kubelet installed |
| kubectl | PASS | kubectl installed |
| gpu-detected | PASS | GPU detected |
| gpu-support | PASS | NVIDIA GPU support path detected |
| nvidia-driver | PASS | NVIDIA driver detected |
| cuda | PASS | CUDA/NVIDIA management stack detected |
| nvidia-container-toolkit | PASS | NVIDIA Container Toolkit detected |
| ram-basic-ai | PASS | RAM is sufficient for basic AI workloads |
| disk-free | PASS | at least 50 GiB free disk |

## Technical Appendix

- Current OS: Ubuntu 24.04 LTS
- Recommended production OS: Ubuntu 24.04 LTS
- Reason: Linux NVIDIA platform is suitable for production AI inference when runtime and Kubernetes components are configured.
- Kernel range: Linux >= 6.8 for Ubuntu 24.04 GPU workers; stable vendor kernel for control-plane
- THP: madvise for mixed AI workloads
- Swap: Disable swap for Kubernetes nodes.
- CPU governor: Use performance governor on dedicated inference servers.
- NUMA: Use NUMA-aware placement on multi-socket or multi-GPU servers.
- IOMMU: Enable IOMMU in BIOS/UEFI; use intel_iommu=on for Intel systems. Add iommu=pt only when passthrough/performance isolation is relevant.
- Risk: mitigations=off may improve performance but reduces security; private isolated lab only and never a default recommendation.
