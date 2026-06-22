# M1 Migration Plan — upstream gnark v0.15 base

**시점**: 2026-06-22 · **게이트**: `PRODUCTION_ROADMAP.md §3` G21 (Engine Sovereignty Pivot) · **마일스톤**: M1
**브랜치**: `v2/m1-upstream-gnark-v015` · **선행**: M0 de-risk 완료 (`docs/M0_DERISK_REPORT.md`)

이 문서는 M1(현 bnb-chain gnark v0.10 fork → upstream gnark v0.15 + gnark-crypto
v0.20 이전)의 **권위 있는 실행 계획**이다. M0 spike A/B/C 와 본 M1 진입
정밀조사(2026-06-22)의 측정 결과를 반영한다.

---

## 0. 목표 / 비목표

**M1 = 주권 이전(sovereignty re-platform), COGS-중립.**

- **목표**: 엔진을 bnb-chain gnark fork 에서 떼어내 upstream gnark v0.15 +
  gnark-crypto v0.20 위에서 빌드·테스트 green. fork-전용 API 의존 제거.
- **비목표(M1 아님)**:
  - **비교 재정식화(46-57% COGS)** → **M3 으로 보류**. 이유 §4.
  - **Poseidon2 해시 정체성 변경** → **M2**. M1 은 원조 Poseidon 을 vendor 로
    보존(해시 정체성 불변).
  - **GPU/icicle v3 통합** → **M4**. M1 은 기본(비-icicle) 빌드만 green 보장.
  - **재-ceremony** → **M5**. M1 은 키 재생성 안 함(R1CS 변경은 M5 ceremony 가 흡수).

---

## 1. 결정 잠금 (이 브랜치에서 확정)

| # | 결정 | 근거 |
|---|---|---|
| **D-M1-1** | **vendor-shim** — 원조 Poseidon(host + circuit)을 sovereign 내부 패키지로 vendor, M1 을 독립 green 으로 착지. M2 에서 Poseidon2 로 교체. | upstream v0.15/gnark-crypto v0.20 에 원조 Poseidon 부재(§3). audit trail 분리(주권 이전 ↔ 해시 정체성 변경). |
| **D-M1-2** | **비교자 = semantics-preserving 충실 이식** — fork `*NOp` 알고리즘을 `core/circuit/cmp.go` 에 1:1 재구현. **rangecheck 재정식화(M3)는 하지 않음.** | unsupervised 실행 + soundness-critical 변경 격리. M1 의 stated 목표(주권, COGS-중립)는 reformulation 없이 달성. §4. |
| **D-M1-3** | **기본 빌드 green 기준** — `go build ./... && go vet ./... && go test -short ./...` (비-icicle 태그). `prove_icicle.go`(`//go:build icicle`)는 M4 까지 dormant 허용. | icicle v1→v3 전환은 M4. 기본 빌드는 `prove_cpu.go` 경로라 icicle 백엔드 미링크. §3.6. |

> ⚠️ **사용자 검토 요망 (D-M1-2)**: 사용자는 직전 세션에서 "proven 46%
> 재정식화를 M1 에 흡수"(결정 3)를 승인했다. 본 계획은 그것을 **M3 으로
> 재배치**한다 — autonomous 실행 중 soundness-critical 변경을 검토 없이
> 반영하지 않기 위함이다. M1 helper 는 재정식화를 **한 곳 body-swap** 으로
> 만들도록 설계되어, M3 에서 검토와 함께 사소하게 적용 가능하다(§4.3).

---

## 2. 측정된 이전 표면 (정밀조사 2026-06-22)

upstream 컴파일을 **막는** fork 종속 + 변경 필요 표면. (전수 인벤토리는 본
세션 조사 로그; 핵심만 표로.)

| 표면 | 현황(fork v0.10) | upstream v0.15/0.20 | 조치 | 슬라이스 |
|---|---|---|---|---|
| `gnark-crypto/.../fr/poseidon` (**host 원조 Poseidon**) | 14 파일 (`core/tree`, `core/host/{merkle,account}`, `pkg/verifier`, parsers…) | **제거됨**(v0.20: poseidon2 만) | vendor → 내부 host 패키지 | **2** |
| `gnark/std/hash/poseidon` (**circuit 원조 Poseidon**) | 6 파일 (`core/circuit/{merkle,commitment}` + 4모델) | **제거됨**(v0.15: poseidon2 만) | vendor → 내부 circuit 패키지 | **2** |
| `api.AssertIsLessOrEqualNOp` (fork frontend 확장) | 21 사이트, **전부 omitRangeCheck=true** | **부재**(fork-only) | `corecircuit.AssertLessOrEqual` 충실 이식 | **3** |
| `api.CmpNOp` (fork frontend 확장, 3-way 반환) | 6 사이트, **전부 omitRangeCheck=true** | **부재**(fork-only; `cmp.BoundedComparator`는 3-way 미지원) | `corecircuit.Cmp` 충실 이식 | **3** |
| `std/lookup/logderivlookup` | `*Table`(struct 포인터) 명시 6 사이트 | `Table`(interface) | `*logderivlookup.Table` → `logderivlookup.Table` | **4** |
| go.mod replace (bnb fork) | gnark v0.10.1 / gnark-crypto v0.14.1 | gnark v0.15.0 / gnark-crypto v0.20.0, replace 제거 | bump + `go mod tidy` | **4** |
| `prove_icicle.go` (`backend.WithIcicleAcceleration`) | icicle v1.1.0 | icicle v3(gnark v0.13+) | **M4 보류**(기본 빌드 미컴파일) | (M4) |

**STABLE (변경 불요, 검증된 표면)**: `rangecheck.New/.Check`,
`groth16.Setup/Prove/Verify`, `frontend.Compile`/`r1cs.NewBuilder`,
`frontend.NewWitness`/`witness.New`/`.Public()`, `solver.RegisterHint`,
`ecc.BN254.ScalarField()`/`fr.Element` 구성. (출처: upstream v0.15 소스 직접
확인 — 본 세션 조사.)

---

## 3. 왜 vendor-shim — 원조 Poseidon 부재 (구조적)

upstream gnark v0.15 `std/hash` = mimc·poseidon2; gnark-crypto v0.20 `bn254/fr`
= poseidon2(원조 poseidon 디렉터리 삭제). zkpor 의 account leaf·SMT 노드·batch
commitment 는 **전부 원조 Poseidon over BN254**. → upstream 으로 가는 순간
host·circuit 양쪽에서 원조 Poseidon import 가 컴파일 불가.

**vendor-shim**: bnb fork 의 원조 Poseidon 소스(host `poseidon.go`+`constants.go`,
circuit `poseidon.go`+`constants/`)를 repo 내부 sovereign 패키지로 복사하고
import 를 그쪽으로 스왑한다. 효과:

1. **M1 독립 green** — upstream 위에서도 원조 Poseidon 사용 가능.
2. **해시 정체성 불변** — vendored = fork 와 바이트 동일 → M1 에서 해시 변경 0
   (등가성 테스트로 freeze). 해시 정체성 변경은 **M2**(Poseidon2)로 격리.
3. **주권** — 핵심 해시가 외부 fork 가 아닌 repo 소유 코드가 됨(M2 Poseidon2
   교체·M6 audit 의 대상이 명확).

---

## 4. 왜 비교 재정식화(M3)를 M1 에서 분리하나

### 4.1 측정된 사실 (본 세션, fork 소스 직접 확인)

- fork `AssertIsLessOrEqualNOp(v, bound, maxBits, omitRangeCheck)`:
  `omitRangeCheck=true` 면 operand range-check 생략(caller 가 pre-bound 보장),
  `res = v + 2^maxBits − bound − 1` 의 top bit==0 으로 `v ≤ bound` 강제.
- fork `CmpNOp(i1,i2,maxBits,omitRangeCheck)`: `Select(i1==i2, 0,
  Select(topbit, 1, -1))` 로 −1/0/1 반환(3-way).
- **27 사이트 전부 `omitRangeCheck=true`** = 기존 회로가 이미 operand
  pre-boundedness 를 가정(감사받은 lineage 의 전제).

### 4.2 두 경로

| | semantics-preserving 이식 (M1) | rangecheck 재정식화 (M3) |
|---|---|---|
| 코드 | fork 알고리즘 1:1 (`res`-trick) | `r.Check(Sub(bound,v), maxBits)` |
| 제약 | ~동일(COGS-중립) | **~9** (≤ 64bit: 67→9) |
| soundness | **동일**(같은 계산) → audit 불요 | 동일 전제 + 방향(M0 실증) → **per-site audit** |
| 양쪽 스택 | ✅ (표준 primitive) | ✅ (rangecheck 양쪽 존재) |

### 4.3 M3 seam

`core/circuit/cmp.go` 의 `AssertLessOrEqual` body 한 곳을
`r.Check(api.Sub(bound, v), maxBits)` 로 교체하면 M3 의 46% 가 적용된다
(signature 에 `r frontend.Rangechecker` 추가). 호출부 27곳은 그대로. 따라서
M1 의 충실 이식은 M3 의 비용 0 전제이자 깨끗한 seam 이다. `CmpNOp`(특히
`t4 utils:135`, `t3 utils:108` 의 sentinel-tier 조건부 3-way)는 단순 rangecheck
치환 불가 → M3 에서 per-site audit 후 처리(57% 잠재력).

---

## 5. 슬라이스 계획 (각 슬라이스 = green commit)

> 핵심 설계: **슬라이스 1–3 은 fork 스택 위에서** 수행(트리 green 유지, 원조
> API 가 살아있어 vendored/helper 와 **등가성 테스트 가능**). **슬라이스 4 만**
> 스택을 flip. 가장 위험한 go.mod bump 이 마지막, 그 시점엔 fork-전용 심볼이
> 이미 0.

| # | 슬라이스 | 스택 | 검증 | 상태 |
|---|---|---|---|---|
| 1 | 플랜 문서 + `.gitignore *.pprof` | — | (docs) | ✅ `62fd1fa` |
| 2 | 원조 Poseidon vendor(host+circuit) + import 스왑(26) + **KAT freeze**(host + circuit↔host) | fork | build/vet/test green | ✅ `ed33098` |
| 3 | `core/circuit/cmp.go`(`AssertLessOrEqual`,`Cmp`) + 27 사이트 이전 + **soundness 테스트** | fork | build/vet/test + 4모델 e2e green | ✅ `7bbc71c` |
| 4 | go.mod → **gnark v0.15.0 / gnark-crypto v0.20.1**, replace 제거, `*Table`→`Table`(6), cmpcost 이전, `go mod tidy` | **upstream** | build/vet/test-short green; 4모델 e2e green | 진행 |
| 5 | HANDOFF + 로드맵 progress 갱신 | — | (docs) | 진행 |

### 검증 기준 (AGENTS.md)
```bash
go build ./...
go vet ./...
go test -short ./...
```
- 슬라이스 2: 원조 Poseidon vectors 가 vendored 와 fork 에서 동일 digest.
- 슬라이스 3: `corecircuit.AssertLessOrEqual`/`Cmp` 가 fork `api.*NOp` 와 동일
  입력에서 동일 결과(test.IsSolved / 직접 비교).
- 슬라이스 4: 4모델 회로 compile + setup_test + e2e(-short) green. **단,
  키 byte-equivalence 는 기대 안 함**(M1 은 회로 동일성 유지가 목표이나
  upstream R1CS blueprint 차이로 키는 다를 수 있음 — 재-ceremony 는 M5).

---

## 6. 리스크 / 보류 / audit 잔여

- **icicle(M4)**: `prove_icicle.go` 는 upstream v0.15 + `-tags icicle` 에서
  `backend.WithIcicleAcceleration`/icicle v3 시그니처 변동으로 깨질 수 있음.
  M1 은 기본 빌드만 보장하고 이 파일을 **건드리지 않는다**(M4 처리). HANDOFF 명시.
- **D-M1-2 보류분(사용자 검토)**: 46%(9 hot 사이트) reformulation + 57%(CmpNOp
  조건부) — M3 에서 supervised. seam 준비됨(§4.3).
- **키/ceremony**: M1 의 비교자 이식은 COGS-중립이라 R1CS ~동일 의도지만,
  upstream blueprint 차이로 setup 키가 fork 와 다를 수 있다. v2 는 어차피 M5 에서
  단일 재-ceremony → M1 에서 키 동일성 비요구. (AGENTS.md byte-equivalence 규칙은
  "동일 키 기대" 이식에 적용 — M1 은 의도적 스택 변경이라 예외, 본 문서가 근거.)
- **const-bound 비용**: M1 helper 는 var-path `res`-trick 을 const-bound
  사이트에도 적용(fork 의 const 최적화 경로 미복제) → 극소 제약 증가(<0.1%,
  M3 reformulation 이 어차피 제거). "~COGS-중립" 허용 범위.

---

## 7. 진행 로그

- 2026-06-22 — 슬라이스 1~4 완료 (브랜치 `v2/m1-upstream-gnark-v015`).
  - **결과**: 엔진(`core/`+`pkg/`)이 **upstream gnark v0.15.0 + gnark-crypto
    v0.20.1** 위에서 `go build`/`go vet`/`go test -short` green. 4모델
    setup smoke + t1 full e2e(prove/verify) green(fork·upstream 양쪽 확인).
  - **fork 종속 제거**: `*NOp` 비교자 → sovereign helper, 원조 Poseidon
    (host+circuit) → vendor, replace 디렉티브 제거. fork-전용 심볼 0.
  - **부수 변화(예상)**: `go` directive 1.22 → **1.25.7**(gnark-crypto v0.20
    요구). icicle indirect deps(`ingonyama-zk/icicle`,`iciclegnark`)는 기본
    빌드에서 **드롭**됨(M4에서 upstream icicle v3로 재도입).
  - **measurement 도구**: `tools/cmpcost` 를 sovereign helper 로 이전(upstream
    재측정 가능). `tools/hashshare` 등 나머지는 무변경 컴파일.
  - **미반영(후속)**: `prove_icicle.go`(`//go:build icicle`)는 손대지 않음 —
    `-tags icicle` 빌드는 upstream icicle v3 전제라 **M4**. 기본 빌드는 영향 없음.
