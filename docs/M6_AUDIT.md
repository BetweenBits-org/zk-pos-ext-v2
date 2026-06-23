# M6 — Sovereign Audit Readiness (독자 audit 준비)

**시점**: 2026-06-23 · **게이트**: `PRODUCTION_ROADMAP.md §3` G21, M6 · **브랜치**: `v2/m6-audit` (M5 위)
**선행**: M1(upstream gnark v0.15) + M3(비교 재정식화) + M2(Poseidon2) + M5(재-ceremony 리허설)

이 문서는 M6 의 **권위 있는 계획 + audit scope manifest + soundness dossier** 이다.
North star 의 *"독자 audit"* 는 빌린 Binance 신뢰를 외부 감사로 대체하는 것이며,
그 감사가 검토할 **대상물·증거·위협모델**을 엔진 쪽에서 닫는 것이 M6 의 엔지니어링
범위다.

---

## 0. 목표 / 비목표

**목표 (audit-readiness 엔지니어링)** — 외부 감사인이 회로 soundness 를 검토할 수
있도록 대상물과 증거를 준비한다.

1. **full-batch 적대적 tamper fixture** — M3 §6 / roadmap D9 가 M6 로 미룬 잔여.
   tampered *전체* witness 가 거부됨을 4모델에서 실증(현재는 격리 미니회로 단위
   테스트 + valid e2e 뿐).
2. **soundness dossier** — M3 §0/§2 항등식 증명, M2 해시 정체성, public-statement
   바인딩, 보장 경계(`docs/01`)를 외부 감사인용 **단일 진입점**으로 통합.
3. **audit scope manifest** — 회로 정체성(M5 r1cs SHA), 4모델, 하드코딩 해시 상수,
   in/out-of-scope 경계를 명시.

**비목표 (거버넌스 — 별도 트랙, 본 브랜치 범위 밖)**

- 외부 audit 펌 engagement (계약·일정·비용).
- 프로덕션 MPC ceremony (`docs/M5_CEREMONY.md §5`: 다자 contribution, EC2
  production shape, 공개 vk 배포). M6 는 *audit 될* 회로를 고정할 뿐, ceremony 를
  실행하지 않는다.
- 외부 audit 와 ceremony 의 **동일성 바인딩**(audit 된 회로 == ceremony 된 r1cs)은
  M6 manifest 가 *앵커*(r1cs SHA)를 제공하고, 실제 대조는 프로덕션 ceremony 거버넌스.

---

## 1. M6 = 두 부분 (engineering vs governance)

| 부분 | 내용 | 본 브랜치 |
|---|---|:--:|
| **A. audit-readiness** | 감사 대상물·증거·위협모델 준비 (§0 목표) | ✅ |
| **B. 외부 audit + MPC ceremony** | 감사 펌 engage, 다자 ceremony, 공개 vk | ❌ 거버넌스 |

M5 가 ceremony 를 *리허설*(거버넌스 분리)했듯, M6 는 audit 을 *readiness* 까지
엔지니어링하고 펌 engagement 는 거버넌스로 분리한다. 두 분리는 같은 패턴 —
**엔진이 닫을 수 있는 것은 닫고, 다자·외부·계약이 필요한 것만 게이트로 남긴다.**

### M4 와의 독립성
체인상 M4(GPU) 가 M6 앞이지만, GPU 통합은 **prover 백엔드 교체**일 뿐 R1CS /
회로 soundness 를 바꾸지 않는다(같은 r1cs, 다른 prover). 따라서 M6 는 M4 없이
M5 위에서 진행 가능하다. (M4 가 나중에 landing 해도 audit 대상 회로는 불변.)

---

## 2. Audit scope manifest

### 2.1 감사 대상 회로 정체성 (M5 에서 고정)

회로 정체성 = **`.r1cs` SHA-256** (결정적, 재현 가능, "무엇을 증명하는가"의 공개
앵커; `docs/M5_CEREMONY.md §3`). 외부 audit 은 이 r1cs 를 검토하고, 프로덕션
ceremony 는 이 r1cs 를 ceremony 한다(동일성 = trust-root 무결성).

| 모델 | .r1cs SHA-256 (회로 정체성) |
|---|---|
| t1_simple_margin | `891887d2c5e6b8ec…cd8399216` |
| t2_static_haircut_margin | `c90a47227f048258…9ec465b94` |
| t3_tiered_haircut_margin_1pool | `3adee6152b4a6c01…8c4223d4` |
| t4_tiered_haircut_margin_3pool | `a41629c03210a9e7…04a22c61` |

> ⚠️ 위 SHA 는 M5 리허설 shape(cap5 / 5_10)의 r1cs. 프로덕션 shape(cap50 등)는
> 회로 *파라미터*가 달라 SHA 가 다르다 — manifest 는 audit 시점의 production
> shape 에서 재고정(슬라이스 3 에서 절차 명시). 회로 *로직* 정체성은 동일.

### 2.2 해시 정체성 (Poseidon2, M2 에서 고정)

엔진의 모든 해시 = **Poseidon2 over BN254**, MD (width 2 / rf 6 / rp 50, init 0).
account leaf · SMT 노드 · batch commitment · assetId 해시 전부 Poseidon2
(`docs/M2_POSEIDON2.md`). 하드코딩 해시 상수 전수(setup 전 갱신 필수):

| 상수 | 위치 | Poseidon2 값 |
|---|---|---|
| `EmptyAccountLeafNodeHash` (×4) | `core/solvency/*/circuit/constants.go` | `22f50b93…e8cacc` (`Poseidon2(0,0,0,0,0)`) |
| `emptyAccountTreeRootHex` | `pkg/verifier/verifier.go` | `195bfc9abc…aa613d` (빈 depth-28 tree root) |

> M2 교훈(M5 가 검출): 해시 정체성 상수 audit 은 `core/` 뿐 아니라 `pkg/verifier`
> (검증 비즈니스로직)까지 포함해야 하고, in-memory e2e 가 아니라 full-service
> smoke 만이 verifier chain check 를 실행한다.

### 2.3 Public statement (감사가 검증할 "주장")

각 배치 proof 의 **유일한 public input = `BatchCommitment`** (모든 4모델):

```
BatchCommitment == Poseidon2(beforeAccountRoot, afterAccountRoot,
                             beforeCexCommit, afterCexCommit)
```

(`core/circuit/commitment.go`, 각 모델 `circuit/batch_create_user_circuit.go`).
즉 proof 는 *비공개* witness(전 사용자 잔액·자산)가 *공개* commitment 에 바인딩된
before/after account root + CEX commitment 와 정합하며, 모델 제약을 통과함을 주장.

### 2.4 In-scope / Out-of-scope

**In-scope (감사 대상)**:
- 4모델 batch-create-user 회로 soundness (각 사용자 솔밴시 조건).
- 비교 재정식화(≤/strict</sentinel → rangecheck of difference) 정합성 (M3).
- Poseidon2 stack: upstream 파라미터 적정성 + host==circuit 일치 (M2).
- SMT depth-28 account tree + before/after root chain 바인딩.
- batch commitment 바인딩 (public statement §2.3).

**Out-of-scope (zk 가 단독 보장 못 함 / 별도 트랙)**:
- **omission 공격** — 거래소가 dataset 에 *포함시키지 않은* 사용자/계정의 존재.
  zk 단독 보장 불가. 보완책: 사용자 self-inclusion verifier(G14) +
  AccountIDProvider scheme 공개 + 외부 audit (`docs/01-project-context.md`).
- **MPC ceremony 자체의 무결성** — 다자 contribution 정직성(거버넌스, M5 §5).
- **host ETL / parser** — snapshot CSV → canonical witness 변환. 회로 soundness 와
  직교(별도 fixture: `core/snapshot/*/parser_test.go`). audit 은 *회로* 경계.

---

## 3. Soundness dossier (외부 감사인용 단일 진입점)

> 본 절은 기존 증거를 **외부 감사인이 따라갈 수 있는 순서로 통합**한다. 새 증명을
> 만들지 않고, 흩어진 증거(M2/M3 + 본 M6 fixture §4)에 단일 인덱스를 제공한다.

### 3.1 비교 재정식화 (M3) — 가장 큰 audit 표면
- **항등식 증명**: `docs/M3_REFORMULATION.md §0`(`v≤bound ⟺ bound−v∈[0,2^w)`;
  `a<b ⟺ b−a−1∈[0,2^w)`) + §2-P3(sentinel 3-way 동치 증명).
- **direction soundness**: 핵심 위험은 *방향*(`bound−v` vs `v−bound`). 역방향이면
  valid 가 wrap 되어 거부됨.
- **단위 증거**: `core/circuit/cmp_test.go` — `TestAssertLessOrEqual`(≤),
  `TestAssertLess`(strict), `TestSentinelLowerBound`(P3). 격리 미니회로에서 각
  패턴 accept-valid / reject-invalid.
- **full-batch 증거**: M6 슬라이스 2 tamper fixture (§4, landed). `TestT1FullBatchTamperRejection`
  (t1: P1 격리+경계, P2) + `TestT3FullBatchTamperRejection`(t3: P3 sentinel, t3-≤).
  ✅ M3 §6 잔여 닫힘.

### 3.2 Poseidon2 해시 정체성 (M2)
- **host==circuit**: `TestPoseidon2HostMatchesCircuit`,
  `TestEnginePoseidonArities`(arity 1..15). host-계산 witness 가 circuit 만족 보장.
- **하드코딩 상수**: §2.2 (2개, Poseidon2 로 갱신·검증).
- **파라미터 적정성**: upstream gnark v0.15 / gnark-crypto v0.20 의 audit 된
  Poseidon2 (sovereign = 해시 *선택·ceremony·audit* 소유, 코드 fork 아님).

### 3.3 Public-statement 바인딩
- §2.3 commitment 식. circuit 이 `BatchCommitment == Poseidon2(roots, cex)` 를
  assert(각 모델 `batch_create_user_circuit.go`).
- account root chain: before/after root 가 SMT 갱신으로 연결(per-user op).

### 3.4 보장 경계 (strong guarantee)
> **"주어진 user balance dataset 이 published CEX totals 와 산술적으로 일치하며,
> 선택된 솔밴시 모델의 각 사용자 조건을 통과한다."**

zk 가 보장하지 **않는** 것 = omission(§2.4). 보완책 명시. (`docs/01`.)

---

## 4. full-batch tamper fixture (슬라이스 2, landed)

### 닫은 gap
- `cmp_test.go` = 격리 미니회로(전 회로 컨텍스트 없음).
- 4모델 e2e / smoke = *valid* witness 만 prove/verify (방향은 실증하나 거부 미실증).
- → **tampered 전체 witness 의 제약 위반이 회로에서 거부됨**을 본 fixture 가 실증
  (해시-바인딩된 full witness 에서의 거부 = M3 §6 이 M6 로 미룬 잔여).

### 베이스 하네스
`core/solvency/t1_simple_margin/host/prover_e2e_test.go` 패턴:
`build SMT → buildBatch → SetBatchCreateUserCircuitWitness → frontend.NewWitness →
Compile → ccs.Solve`. valid witness 로 Solve 성공 = baseline. **tamper fixture =
valid witness 를 host 입력/필드 한 곳에서 오염시켜 `Solve` 가 실패(constraint
not satisfied)함을 assert.** (Setup+Prove 불요 — Solve 가 제약 위반을 직접 노출,
훨씬 빠름.) **격리 핵심**: host `buildBatch` 가 해시·root·commitment·CEX 합을
입력으로부터 *정직하게* 재계산 → 단일 tamper 가 유일한 불일치.

### tamper 벡터 ↔ 패턴 ↔ 실측 (landed)
| tamper | 재정식화 패턴 | 실증 테스트 | 격리 |
|---|---|---|:--:|
| insolvency (debt>equity) | P1 `≤` | `TestT1FullBatchTamperRejection/P1_*` | ✅ debt==equity 경계 accept 로 ≤ 가 유일 판별자임 실증 |
| asset index 비증가 | P2 strict `<` | `…/P2_asset_order_strict_less` | reject |
| collateral tier 상향 위조 | P3 sentinel | `TestT3FullBatchTamperRejection/P3_sentinel_over_tier` | reject (collDiff<0 wrap) |
| debt>haircut(collateral) | P1 `≤` (t3 사이트) | `…/P1_insolvency_debt_gt_haircut` | reject |
| public BatchCommitment 위조 | commitment 바인딩(§2.3) | `…/commitment_binding` | reject |
| AfterAccountTreeRoot 위조 | root chain 바인딩 | `…/account_root_binding` | reject |

→ **재정식화 3패턴(P1·P2·P3) + 2 바인딩 전부 full-batch 적대적 reject 실증.**

### 모델 커버리지 / 잔여
- **패턴 커버리지 = 완전**: P1(t1 격리+경계, t3 haircut 사이트), P2(t1), P3(t3),
  binding(t1). 재정식화는 모든 모델이 **공유 helper**(`core/circuit/cmp.go`,
  동일 코드 경로)를 호출 → t1/t3 에서 닫힌 패턴은 t2/t4 에서도 동일 코드.
- **잔여(외부 audit)**: per-model t2/t4 *전용* full-batch fixture 는 미작성 —
  t2/t4 의 valid witness 인메모리 구성(haircut_bp / 3-pool tier 곡선)은 실제
  testdata/DB 하네스가 더 적합. t2/t4 회로 패턴은 위 공유-helper 등가로 커버되며,
  per-model 적대적 fixture 는 외부 audit 하네스 범위(§6).

### 검증
```bash
go test ./core/solvency/t1_simple_margin/host/ -run TestT1FullBatchTamperRejection
go test ./core/solvency/t3_tiered_haircut_margin_1pool/host/ -run TestT3FullBatchTamperRejection
```
둘 다 green (valid solves; 모든 tamper reject). `-short` 스킵(compile heavy).

---

## 5. 슬라이스 계획 (각 = green commit)

| # | 슬라이스 | 검증 | 상태 |
|---|---|---|---|
| 1 | 본 문서 (plan + scope manifest + dossier 골격) | (docs) | ✅ |
| 2 | full-batch tamper fixture (§4): 패턴별 reject 실증 (t1+t3) | `go test` green | ✅ |
| 3 | dossier 완성(tamper 결과 인용) + manifest 확정 + HANDOFF/roadmap/memory | (docs) | 진행 |

### 검증 기준 (AGENTS.md)
```bash
go build ./...
go vet ./...
go test -short ./...
go test ./core/solvency/...   # tamper fixture (non-short)
```

---

## 6. 잔여 / 외부 audit 인터페이스

- **외부 audit engagement** = 거버넌스(§0 비목표). M6 readiness 가 감사인에게
  제공하는 입력 = 본 dossier(§3) + manifest(§2) + tamper fixture(§4) + 회로 소스.
- **MPC ceremony 동일성** = M5 §5.4 / 본 §2.1. audit 된 회로 == ceremony 된 r1cs
  대조는 프로덕션 ceremony 거버넌스.
- **production shape manifest** = audit 시점의 production shape(cap50 등)에서
  `cmd/keygen` 으로 `.r1cs` 재생성 → SHA-256 재고정(절차 = `docs/M5_CEREMONY.md §2`).
  회로 *로직* 정체성은 shape 불변(파라미터만 다름).
- **per-model t2/t4 적대적 fixture** = 외부 audit 하네스(실제 testdata/DB) 범위
  (§4 모델 커버리지). 패턴은 공유 helper 등가로 이미 커버.

## 7. 진행 로그
- 2026-06-23 — 슬라이스 2: full-batch tamper fixture landed. t1(P1 격리+경계,
  P2, commitment, root) + t3(P3 sentinel, t3-≤ haircut). 재정식화 3패턴 + 2바인딩
  전부 적대적 reject 실증. P1 격리 = debt==equity 경계 accept 로 확증. 회귀 green.
- 2026-06-23 — 슬라이스 1: M6 audit 계획 + scope manifest + dossier 골격. 브랜치
  `v2/m6-audit` (M5 위).
