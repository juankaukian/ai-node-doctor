# AI Node Doctor Report

## Executive Summary

- Best role: local-ai-workstation
- Overall AI readiness: 68/100 (fair)
- Main blocker: no CUDA
- Highest-value next step: Keep this Mac for local AI development; use Linux NVIDIA/CUDA for production workloads.
- Should this run production AI infrastructure?: no for production Kubernetes GPU serving; yes for local AI development and prototypes

## AI Readiness Breakdown

| Category | Score | Level | Explanation |
|---|---:|---|---|
| Compute | 90 | excellent | CPU core/thread count supports orchestration, local development, and CPU-side model work. |
| Memory | 85 | excellent | Unified memory is strong for local Metal inference but shared with the OS and applications. |
| Accelerator ecosystem | 69 | fair | Metal is good locally, but the production AI/Kubernetes ecosystem is CUDA-oriented. |
| Local inference | 95 | excellent | Ollama and llama.cpp with Metal are strong local inference paths. |
| Kubernetes readiness | 12 | unsuitable | macOS Apple Silicon is not a production Kubernetes GPU worker target. |
| Production inference | 35 | weak | Good for local/prototype inference, weak for scalable multi-user production serving. |
| Storage | 90 | excellent | Free disk capacity for models, containers, datasets, and logs. |

## Role Suitability

| Role | Score | Rating | Reason |
|---|---:|---|---|
| local-ai-workstation | 97 | excellent | Recommended. Apple Silicon unified memory with Metal is strong for local AI development. 32 GiB or more memory supports practical local model work. |
| ai-inference-node | 78 | good | Good local inference node with Metal-backed Ollama or llama.cpp. |
| kubernetes-control-plane-lab | 67 | possible | Can be used for local/lab Kubernetes control-plane testing. Docker Desktop or VM-based Kubernetes is suitable for local labs. |
| kubernetes-control-plane-production | 15 | not-suitable | Production control-plane prefers stable Linux, containerd, kubelet, and fast disk. |
| kubernetes-gpu-worker-lab | 25 | poor | GPU worker lab suitability depends on accelerator and Kubernetes runtime support. |
| kubernetes-gpu-worker-production | 10 | not-suitable | Production GPU workers require Linux, production CRI, and schedulable GPU device plugins. |
| production-ai-inference-server | 45 | poor | Useful for light production-like testing, but not ideal for scalable production serving. |

## Use-Case Suitability

| Use Case | Score | Rating | Runtime | Reason |
|---|---:|---|---|---|
| local-chatbot | 92 | excellent | Ollama/llama.cpp with Metal | Excellent fit for interactive local chat with 7B/8B and quantized 14B models. |
| rag-development | 90 | excellent | Ollama + Qdrant/Chroma | Excellent local RAG development workstation. |
| ai-coding-assistant | 90 | excellent | Ollama/llama.cpp with editor integration | Excellent for local coding assistants with practical quantized models. |
| agent-workflows | 78 | good | Ollama + local API services | Good for single-user agent prototyping and tool workflows. |
| local-api-prototyping | 78 | good | Ollama or llama.cpp server | Good for local API prototypes, not production concurrency. |
| small-team-shared-inference | 45 | poor | Ollama/llama.cpp | Possible for very small teams, but unified memory and thermals limit concurrency. |
| production-multi-user-api | 30 | poor | Linux NVIDIA + vLLM/TGI recommended | Poor fit for production multi-user inference. |
| production-kubernetes-gpu-serving | 5 | unsuitable | Linux NVIDIA Kubernetes | Unsuitable as a production Kubernetes GPU serving node. |
| fine-tuning-small-models | 55 | possible | MLX/llama.cpp ecosystem | Possible for small experiments, not a primary fine-tuning platform. |
| fine-tuning-large-models | 8 | unsuitable | Dedicated NVIDIA GPUs | Unsuitable for large-model fine-tuning. |
| batch-inference | 55 | possible | Ollama/llama.cpp | Possible for local batch jobs if latency is not critical. |
| model-benchmarking | 74 | good | Ollama/llama.cpp/MLX | Good for local Apple Silicon benchmarking, not CUDA production benchmarking. |

## AI Workload Capacity

| Model | Quant | Fit | Performance | Memory | Runtime | Recommended Use |
|---|---:|---|---|---:|---|---|
| 7B/8B | FP16 | yes (possible) | moderate | 17.9 / 32.0 GiB | Ollama/llama.cpp with Metal | experimentation and single-user workloads |
| 7B/8B | Q8 | yes (excellent) | excellent | 8.9 / 32.0 GiB | Ollama/llama.cpp with Metal | interactive local chatbot, coding, and RAG development |
| 7B/8B | Q4 | yes (excellent) | excellent | 4.5 / 32.0 GiB | Ollama/llama.cpp with Metal | interactive local chatbot, coding, and RAG development |
| 14B | FP16 | yes (possible) | slow | 31.3 / 32.0 GiB | Ollama/llama.cpp with Metal | tight experimentation, not daily serving |
| 14B | Q8 | yes (good) | good | 15.6 / 32.0 GiB | Ollama/llama.cpp with Metal | local reasoning, coding, and RAG development |
| 14B | Q4 | yes (good) | good | 7.8 / 32.0 GiB | Ollama/llama.cpp with Metal | local reasoning, coding, and RAG development |
| 32B | FP16 | no (not recommended) | unusable | 71.5 / 32.0 GiB | Ollama/llama.cpp with Metal | Use a smaller or more quantized model. |
| 32B | Q8 | no (not recommended) | unusable | 35.8 / 32.0 GiB | Ollama/llama.cpp with Metal | Use a smaller or more quantized model. |
| 32B | Q4 | yes (possible) | moderate | 17.9 / 32.0 GiB | Ollama/llama.cpp with Metal | experimentation and local coding/reasoning, not multi-user serving |
| 70B | FP16 | no (not recommended) | unusable | 156.5 / 32.0 GiB | Ollama/llama.cpp with Metal | Use a smaller or more quantized model. |
| 70B | Q8 | no (not recommended) | unusable | 78.2 / 32.0 GiB | Ollama/llama.cpp with Metal | Use a smaller or more quantized model. |
| 70B | Q4 | no (not recommended) | unusable | 39.1 / 32.0 GiB | Ollama/llama.cpp with Metal | Use a smaller or more quantized model. |

## Detected Hardware

- OS: macOS 14.5 (arm64), kernel 23.5.0
- CPU: Apple Apple M2 Max, 12 cores / 12 threads
- Memory: 32.0 GiB total, 12.0 GiB available
- Memory type: Unified memory
- Memory pressure: Normal
- Disk: 500.0 GiB free of 1024.0 GiB, NVMe: true
- GPU: Apple Apple M2 Max integrated GPU, count 1, Unified memory shared with system RAM (32.0 GiB system memory), API Metal
- GPU note: Apple Silicon uses unified memory shared with system RAM.
- GPU note: Apple Silicon is good for local inference but not suitable as a production Kubernetes GPU worker accelerator.

## Platform and Kubernetes Suitability

- Current platform local AI: Excellent
- Current platform production Kubernetes node: Unsuitable
- Current platform production inference server: Weak
- Recommended production platform: Ubuntu 24.04 LTS + NVIDIA CUDA-capable GPU
- Local Kubernetes through Docker Desktop or a local VM is acceptable for development and labs.
- macOS is not suitable as a production Kubernetes GPU worker.
- Device plugin: Production GPU scheduling is not applicable to Apple Silicon macOS.
- Node Feature Discovery: Not applicable for local macOS development unless testing cluster add-ons in a VM.

## GPU and Runtime Recommendations

- Runtime: Docker Desktop or Podman for local development; Linux containerd for production Kubernetes nodes
- macOS is suitable for local development clusters, not as a production Kubernetes node runtime.
- Docker Desktop or Podman are acceptable local development runtimes on macOS.
- Use Metal-backed runtimes for local inference.
- MIG: Not applicable to Apple Silicon.
- Persistence mode: Not applicable to Apple Silicon.

## Upgrade Recommendations

- No upgrade needed for: local chatbot
- No upgrade needed for: RAG development
- No upgrade needed for: AI coding assistant
- No upgrade needed for: local prototyping
- Bottleneck: no CUDA
- Bottleneck: limited unified memory for 70B-class models
- Bottleneck: not suitable for production Kubernetes GPU scheduling
- Next best action: Keep this Mac for local AI development; use Linux NVIDIA/CUDA for production workloads.
- Linux NVIDIA workstation (medium): Adds CUDA and dedicated VRAM for serious local/prosumer inference. Expected improvement: Broader runtime support and more predictable model placement.
- Linux NVIDIA inference server (high): Better fit for small production inference services. Expected improvement: Enables production serving with vLLM/TGI and containerd.
- Managed GPU capacity (medium): Good for bursty production workloads and benchmarks without buying hardware. Expected improvement: Access to production CUDA infrastructure on demand.
- Avoid spending on: trying to make macOS a production Kubernetes GPU worker
- Avoid spending on: tuning macOS kernel parameters for Linux-only features
- Avoid spending on: buying more storage expecting it to solve CUDA/runtime limitations
- Cloud alternative: managed GPU instance: Use for production-like inference tests or burst capacity.
- Cloud alternative: managed Kubernetes GPU node pool: Use when Kubernetes operations matter more than owning hardware.

## Validation

| Check | Status | Message |
|---|---|---|
| supported-os | PASS | supported or reviewable OS detected |
| supported-architecture | PASS | supported CPU architecture |
| kernel-version | PASS | kernel version detected |
| container-runtime | PASS | Docker Desktop and/or Podman detected for local development |
| kubelet | WARN | kubelet not detected |
| kubectl | PASS | kubectl installed |
| inference-memory | PASS | memory available for small inference |

## Technical Appendix

- Current OS: macOS
- Recommended production OS: Ubuntu 24.04 LTS
- Reason: Apple Silicon macOS is excellent for local AI development.
- Reason: Linux/NVIDIA ecosystem is the production standard for Kubernetes GPU serving.
- Kernel range: macOS managed kernel
