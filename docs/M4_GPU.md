# M4 — GPU 영구 통합 (upstream gnark v0.15 + Icicle v3.2.2)

**시점**: 2026-06-23 · **게이트**: `PRODUCTION_ROADMAP.md §3` G21, M4 · **브랜치**: `v2/m4-gpu-icicle` (M6 위)
**선행**: M1(upstream gnark v0.15) + R13(`docs/R13_GPU_RUNBOOK.md`, v1 fork-vendor GPU 검증)

이 문서는 M4 GPU 통합의 **권위 있는 계획 + v0.15 API 변경 + seam 설계 + EC2 검증
절차**다. North star 의 *"GPU 영구 통합 = 최저 prove-COGS"* 를 닫는다.

---

## 0. 목표 / 비목표

**목표**

1. **GPU prove seam 을 upstream gnark v0.15 의 새 icicle API 로 재배선** —
   deprecated `WithIcicleAcceleration()` → `backend/accelerated/icicle/groth16`
   별도 백엔드(§1). CPU 빌드 무손상.
2. **Icicle v3.2.2 영구 통합** — R13 의 "fork 벤더 미결정"을 **upstream 채택으로
   해소**(§1). go.mod 에 `icicle-gnark/v3` 명시.
3. **새 EC2 GPU 박스에서 실측** — `-tags icicle` 빌드 + GPU prove roundtrip +
   대형 shape 속도 측정(§4, part B).

**비목표 / 한계**

- **이 개발 머신(darwin/arm64, CUDA 없음)에서는 `-tags icicle` 빌드·실행 불가** —
  icicle 은 NVIDIA CUDA 전용. icicle 경로는 **(a) v0.15 소스 대조 코드리뷰 + (b)
  EC2 실측**으로 보증. CPU 경로만 로컬 build/vet/test green.
- 프로덕션 상시 GPU 운영(오토스케일·다중 GPU)은 인프라/거버넌스(별도).

---

## 1. 무엇이 바뀌었나 — v0.15 icicle API (M1 후폭풍)

M1 이 bnb-chain gnark fork(v0.10) → **upstream gnark v0.15** 로 이전하면서 GPU
경로가 구조적으로 바뀌었다.

| | v1 (R13, fork) | v2 (M4, upstream v0.15) |
|---|---|---|
| GPU backend | bnb fork + bb-por Icicle v3 번들(`./gnark-fork` 벤더) | **upstream `backend/accelerated/icicle`** (네이티브) |
| Prove | `groth16.Prove(…, backend.WithIcicleAcceleration())` | `accelerated/icicle/groth16.Prove(r1cs, pk, w, …icicle.Option)` |
| pk 타입 | 표준 `groth16.ProvingKey` | icicle pk = 표준 pk **임베드** + device pointer |
| 의존성 | fork replace + icicle-gnark/v3 | `icicle-gnark/v3 v3.2.2` (fork 불요) |
| `!icicle` 빌드 | option no-op | 새 패키지 함수 **panic** (호출 금지) |

**현 상태의 결함**: `core/host/prove_icicle.go` 가 아직 `WithIcicleAcceleration()`
를 반환 → v0.15 에서 이 옵션은 **런타임 에러**("deprecated, use the ICICLE backend
directly")를 내고, icicle 네이티브를 import 하지도 않는다. 즉 현 `-tags icicle`
빌드는 **GPU 가속이 안 된다**. M4 가 이를 고친다.

**R13 미결정 해소**: R13 의 "(a) fork 벤더 vs (b) BetweenBits fork push" 미결정은
**upstream v0.15 가 icicle 을 네이티브 탑재**하면서 소멸한다 — fork 자체가 불요.
이것이 M1 upstream 이전이 GPU 에 준 직접 이득이다.

---

## 2. seam 설계 — option 식 → 별도-백엔드 식

**핵심 이점**: icicle pk(`icicle/groth16/bn254.ProvingKey`)는 표준
`groth16_bn254.ProvingKey` 를 **임베드** → `.pk` 직렬화 바이트가 동일.
→ **keygen·`.pk` 아티팩트·trusted-setup 계약 전부 불변**. 재배선 지점은 prover 2곳:

1. **pk 로드 생성자** — `groth16.NewProvingKey(BN254)` (CPU) vs
   `accelerated/icicle/groth16.NewProvingKey(BN254)` (GPU). 둘 다
   `groth16.ProvingKey` 인터페이스 반환 → 보유 측 무변경.
2. **Prove 호출** — `groth16.Prove(r1cs, pk, w)` (CPU) vs
   `accelerated/icicle/groth16.Prove(r1cs, pk, w)` (GPU).

기존 `core/host.ProverOptions() []backend.ProverOption` 단일 seam 은 **불충분**
(option 만으로 백엔드 전환 불가). 새 seam:

```go
// core/host/prove_cpu.go   (//go:build !icicle)
func NewProvingKey(curveID ecc.ID) groth16.ProvingKey { return groth16.NewProvingKey(curveID) }
func Prove(cs constraint.ConstraintSystem, pk groth16.ProvingKey, w witness.Witness) (groth16.Proof, error) {
    return groth16.Prove(cs, pk, w)
}

// core/host/prove_icicle.go (//go:build icicle)
func NewProvingKey(curveID ecc.ID) groth16.ProvingKey { return iciclegroth16.NewProvingKey(curveID) }
func Prove(cs constraint.ConstraintSystem, pk groth16.ProvingKey, w witness.Witness) (groth16.Proof, error) {
    return iciclegroth16.Prove(cs, pk, w) // icicle.Option 가변 인자 생략 = 기본(CUDA, dev 0)
}
```

- 4 모델 `prover_runner.go`: `groth16.Prove(r1cs, pk, witness, ProverOptions()...)`
  → `corehost.Prove(r1cs, pk, witness)`.
- `pkg/prover`: pk 로드 시 `groth16.NewProvingKey` → `corehost.NewProvingKey`.
- `ProverOptions()` 제거(또는 deprecated). go.mod: `go get icicle-gnark/v3@v3.2.2`.

**byte-equivalence 불변**: 회로/r1cs 무변경(GPU 는 prove 백엔드 교체일 뿐) →
M5 회로 정체성 manifest(r1cs SHA) 그대로. M4 는 audit(M6)·ceremony(M5) 와 독립.

---

## 3. 검증 분할

| 부분 | 내용 | 어디서 |
|---|---|---|
| **A. seam 재배선** | CPU 경로 build/vet/test green; icicle 경로 v0.15 소스 대조 코드리뷰 | 로컬 (이 머신) |
| **B. GPU 실측** | `-tags icicle` 빌드 + GPU prove roundtrip + 대형 shape 속도 측정 | **새 EC2 GPU 박스** |

이 머신은 CUDA 부재로 icicle 경로 **컴파일 불가** → A 는 CPU 빌드만 보증.
icicle 경로의 컴파일·실행 정합은 전적으로 **B(EC2)** 에서 확정.

---

## 4. EC2 검증 절차 (part B)

R13 절차에서 **fork 벤더 단계 제거**(v2 = upstream 네이티브). 나머지는 R13 재사용.

```bash
# 0. GPU box from DLAMI (driver+CUDA preinstalled; g6.4xlarge = L4 24GB).
aws ssm get-parameter --region us-east-1 \
  --name /aws/service/deeplearning/ami/x86_64/base-oss-nvidia-driver-gpu-amazon-linux-2023/latest/ami-id \
  --query Parameter.Value --output text
aws ec2 run-instances --region us-east-1 --image-id <ami> --instance-type g6.4xlarge \
  --key-name <key> --subnet-id <subnet> --security-group-ids <sg> \
  --tag-specifications 'ResourceType=instance,Tags=[{Key=Name,Value=zkpor-v2-gpu}]'
# scripts/ec2/.env: EC2_HOST=ec2-user@<ip> (+ EC2_KEY, EC2_INSTANCE_ID)

# 1. Go + code + Icicle v3.2.2 native libs (CUDA 12.8)
scripts/ec2/bootstrap.sh
scripts/ec2/sync.sh
scripts/ec2/bootstrap-gpu.sh        # clones icicle-gnark v3.2.2, build.sh -curve=bn254

# 2. NO fork vendoring (v2 = upstream gnark v0.15 native icicle). Just:
#    go.mod already requires icicle-gnark/v3 v3.2.2 (slice 2).

# 3. CPU build + r1cs byte-equivalence (회로 불변 확인)
go build ./cmd/...
go test ./core/solvency/t1_simple_margin/circuit/...

# 4. GPU build (새 seam = accelerated/icicle, NOT WithIcicleAcceleration)
CGO_ENABLED=1 go build -tags icicle -o /tmp/prover-gpu ./cmd/prover/
ldd /tmp/prover-gpu | grep icicle

# 5. GPU prove — 대형 shape (crossover 위: 50_200 ≈ 4.4M 제약)로 속도 실측
PROFILE=profile/t1_reference/t1_reference.toml CAPACITY=50 SHAPE=50_200 \
  scripts/ec2/smoke.sh custom        # CPU keygen+witness
LD_LIBRARY_PATH=/usr/local/lib:/usr/local/cuda-12.8/lib64 \
  ICICLE_BACKEND_INSTALL_DIR=/usr/local/lib/backend ZKPOR_BATCH_SHAPE_OVERRIDE=50_200 \
  /tmp/prover-gpu -profile <t1.toml> -keys-dir <repo>/.artifacts
# → "acceleration=icicle", "ICICLE backend loaded", "proof verify success"

# 6. stop box (halt billing)
aws ec2 stop-instances --region us-east-1 --instance-ids <id>
```

**측정 기대**(R13 기준선): tiny(174k) GPU 느림(0.40×, transfer 지배); 4.4M 에서
**~2.65× overall / ~5.18× prover phase**. 작은 smoke 는 *correctness*, 대형이 *speedup*.

---

## 5. 슬라이스 계획 (각 = green commit)

| # | 슬라이스 | 검증 | 상태 |
|---|---|---|---|
| 1 | 본 문서 (plan + v0.15 API + seam 설계 + EC2 절차) | (docs) | ✅ |
| 2 | seam 재배선 (`corehost.Prove`/`NewProvingKey` + 4 runner + pkg/prover + go.mod) | **CPU** build/vet/test green | ✅ |
| 3 | 런북(R13/bootstrap-gpu) 갱신 + roadmap/HANDOFF/memory + icicle 코드리뷰 기록 | (docs) | ✅ |
| B | 새 EC2 GPU 구성 + `-tags icicle` 빌드 + GPU prove 실측 (§B) | EC2 roundtrip + 속도 | ✅ |

## B. EC2 GPU 실측 결과 (2026-06-23, us-east-1 g6.4xlarge / NVIDIA L4 24GB, CUDA 12.8, icicle v3.2.2)

새 GPU 박스(DLAMI `ami-0c79e83a7bde89fea`)에서 v2 스택을 실측:

- ✅ **`-tags icicle` 빌드+링크** — 재배선한 seam(`prove_icicle.go`)이 upstream
  `accelerated/icicle/groth16` + icicle-gnark/v3 v3.2.2 와 컴파일·링크. 바이너리가
  `libicicle_{device,field_bn254,curve_bn254,…}.so` 링크(로컬에서 불가했던 검증).
- ✅ **GPU prove + verify** — `TestT1GPUProveSmoke`(production seam 경로: 표준
  Setup→직렬화→`corehost.NewProvingKey`(icicle)+UnsafeReadFrom→`corehost.Prove`(GPU)
  →Verify) PASS. `[INFO] ICICLE backend loaded`, "GPU proof verified".
- ✅ **속도 — overall vs prover-phase (`TestT1GPUProveScale`, warm steady-state)**.
  prover-phase = Prove total − witness-solve(CPU, 두 백엔드 공통). prove 2회 측정 →
  **warm(2회차) 보고**(1회차=cold 는 GPU `warmUpDevice` + pk device-pointer setup +
  NTT domain init 의 1회성 비용 포함). GPU 가속은 MSM/NTT(prover-phase)에만 적용.

  | 제약 | solve(CPU) | CPU prover-phase | GPU prover-phase(warm) | **prover-phase** | overall |
  |--:|--:|--:|--:|--:|--:|
  | 6,992,657 | 2.32 s | 16.65 s | 3.25 s | **5.13×** | 3.41× |

  - **v1(R13, 4.4M, L4) = 2.65× overall / 5.18× prover-phase.** v2 = 3.41× / **5.13×**.
    → **prover-phase 가속 보존**(5.13× ≈ 5.18×): fork→upstream + Poseidon2 + 비교
    재정식화로 스택·회로를 통째로 바꿨는데도 GPU MSM/NTT 이점 **무손상**. (제약수는
    회로가 달라 7.0M vs 4.4M — 절대-시간 비교 아님; *배수*가 동일.)
  - **overall(3.41×)은 CPU witness-solve(2.3s)에 희석**된 값 → **장수 prover 파드의
    per-batch COGS 엔 prover-phase(5.13×)가 의미** 있는 지표.
  - cold-start: GPU cold 6.15s → warm 5.57s = 1회성 ~0.6s(device warmup/setup); 상주 파드면 분할상환.
  - 소형: 511,865 제약 overall **1.51×**(prover-phase 는 더 큼) — crossover 는 sub-M 에서 이미 통과.

- ⚠️ **핵심 발견 — `build.sh -curve=all` 필요**(v1 fork 대비 차이): upstream v0.15
  `accelerated/icicle/groth16` dispatcher 가 4커브(bn254 + bls12-377/381 + bw6-761)
  서브패키지를 import → 각 cgo LDFLAGS 가 해당 네이티브 lib 링크 → bn254 만 빌드하면
  `ld: cannot find -licicle_field_bls12_377 …` 링크 실패(엔진은 BN254 만 증명함에도).
  `bootstrap-gpu.sh` 를 `-curve=all` 로 수정(빌드 ~4분→~15분).

### icicle 경로 코드리뷰 (CUDA 부재 → 컴파일 대신 v0.15 소스 대조)
`core/host/prove_icicle.go` (`//go:build icicle`) 를 gnark v0.15 소스와 대조 검증:
- `iciclegroth16.NewProvingKey(ecc.ID) groth16.ProvingKey` — 존재(`accelerated/icicle/groth16/groth16_icicle.go`). icicle pk 는 표준 `groth16_bn254.ProvingKey` 임베드 + `deviceInfo`(nil) → `.pk` 바이트 동일, `UnsafeReadFrom`(인터페이스) 가용.
- `iciclegroth16.Prove(cs, pk, w, …icicle.Option)` — 존재. device pointer 는 첫 Prove 의 `setupDevicePointers`(lazy, `setupMu`) 에서 구성 → load 시 표준 `UnsafeReadFrom` 으로 충분.
- 반환 `groth16.Proof` = backend/groth16.Proof (runner 의 `groth16.Verify` 와 정합).
→ 타입·시그니처 정합 확인. 실제 CGO 링크·실행은 part B(EC2).

---

## 6. 리스크 / 잔여

- **icicle 경로 로컬 미검증**: CUDA 부재 → 코드리뷰 + EC2(part B)로만 보증. 이
  한계를 §3 에 명시.
- **cold-start crash**(R13): 첫 `RunOnDevice` 가 1회 크래시 가능 → 즉시 재실행
  성공. 프로덕션 전 device init 하드닝 필요(별도).
- **crossover**: 소형 배치는 GPU 가 느림 — 대형(≥4M) 에서만 이득. shape 정책은
  COGS 분석(별도).
- **go.mod icicle dep**: `icicle-gnark/v3 v3.2.2` 는 CGO/CUDA — `!icicle`
  빌드에선 import 안 됨(tag-gated) → CPU 빌드 무영향. go.mod 에 `// indirect`
  로 존재. ⚠️ **`go mod tidy` (tag 없이) 는 이 require 를 strip 함** (tidy 가
  `icicle` tag 파일을 분석 안 함) → EC2 `-tags icicle` 빌드 깨짐. tidy 후 반드시
  `go get github.com/ingonyama-zk/icicle-gnark/v3@v3.2.2` 재실행.

## 7. 진행 로그
- 2026-06-23 — part B (prover-phase): 박스 재시작 후 warm/cold + solve 분리 측정. v2
  7.0M **prover-phase 5.13×(warm)** / overall 3.41× → R13 v1 5.18×@4.4M **사실상 동일**
  (가속 보존 실증). gpu_smoke_test.go 에 solve 타이밍 + warm 2회차 추가. 박스 재-stop.
- 2026-06-23 — part B: 새 EC2 L4 박스에서 v2 스택 실측. `-tags icicle` 빌드+링크 OK
  (4커브 lib 필요 발견 → `-curve=all`), GPU prove+verify OK, overall 512k=1.51× /
  7.0M=3.22×(초기, cold-ish). gpu_smoke_test.go(correctness+scale) 추가.
- 2026-06-23 — 슬라이스 2~3: seam 재배선(`corehost.Prove`/`NewProvingKey`,
  4 runner + pkg/prover + go.mod icicle dep). CPU build/vet/test-short + t1 e2e +
  M6 tamper green. icicle 경로 v0.15 소스 대조 코드리뷰(§5). 런북(R13/bootstrap-gpu)
  v2 supersede 반영. 잔여 = part B(EC2 실측).
- 2026-06-23 — 슬라이스 1: M4 계획 + v0.15 icicle API 변경 + seam 설계 + EC2 절차.
  브랜치 `v2/m4-gpu-icicle` (M6 위).
