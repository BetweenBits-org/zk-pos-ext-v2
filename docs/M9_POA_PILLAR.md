# M9 — Two-Pillar PoR: PoA (Reserve-Side) Pillar

이 문서는 엔진의 **정체성 확장** 설계를 담는다 — 단일 PoL(proof-of-
liabilities) 엔진에서 **2-기둥 솔벤시 증명 플랫폼**(PoL **+** PoA, 하나의
커널 공유)으로. 게이트 **G23** / 마일스톤 **M9**.

**STATUS (2026-06-30): S0 게이트 비준 (설계 doc-first, 코드 미착수).**
M8 채택 패턴(D15)과 동일 — 신규 마일스톤 등재 + 설계 doc 먼저, 코드는
S1부터. PoL(t1~t4)은 본 작업 동안 **불변**(아래 §7 불변식).

## Source-of-truth 위치

| 우선순위 | 문서 | 이 문서와의 관계 |
|---:|---|---|
| 1 | `core/kernel/*`, `core/spec/*` 코드 | 커널 원시연산이 우선. 이 문서는 그 경계의 사용 규약. |
| 2 | `docs/01-project-context.md` | 컨셉·strong guarantee. 이 문서는 그 컨셉을 *두 번째 기둥*으로 확장. |
| 3 | `docs/02-module-architecture.md` | module+profile lock. 이 문서는 그 위에 *커널/기둥* lock 추가. |
| 4 | `PRODUCTION_ROADMAP.md` | G23/M9 stage·gate. 이 문서의 결정과 충돌해선 안 됨. |

---

# 1. 배경 — 왜 PoA 기둥인가

## 1.1 PoS + PoA = PoR

솔벤시 증명은 대차대조표 한 장이다: **자산(준비금) ≥ 부채(발행/유저잔고합)**.
현행 거래소 PoR 은 이를 두 반쪽으로 완성한다:

```
PoR = PoS(이 엔진: 발표부채 == Σ유저, 누락불가)  +  PoA(준비금 ≥ 발표부채, 회로 밖 attestation)
```

엔진은 **부채측(PoL)** 만 한다 — `published_total[asset] == Σ_users user[asset]`
(c4, 등식). `cex_assets` 는 *준비금이 아니라 발표된 부채 총액*이며, 준비금
(실제 보유 자산)은 엔진이 보지 않는다(온체인 지갑 서명 등으로 별도 증명).

## 1.2 스테이블코인에선 PoS 슬롯이 빈다

스테이블코인 발행 PoR 을 위 등식에 대입하면:

```
PoR_stablecoin = PoS(???)  +  PoA(준비금 ≥ 발행량)
```

발행량(유통량)이 **온체인 `totalSupply` 또는 거버넌스로 정해진 단일
신뢰가능 숫자**이고 **per-holder 검증이 불필요**하면(이 결정 = 사용자 확인
**No**), 분해할 분산 부채집합이 없다 → **체인이 PoS 를 공짜로 제공** →
엔진의 per-user 부채 기계(c1~c4 계정트리 + 합등식)는 **슬롯이 없다**.

남는 실제 작업은 **자산측 PoA: 준비금 ≥ 발행량**, 즉 엔진이 한 번도 하지
않은 반쪽이다.

## 1.3 트리거 — iMKRW reserve-PoR 데모

`http://15.165.47.240:3100/` (iM뱅크 디지털자산 콘솔, 2026-06-30 확인):
원화 스테이블코인 **iMKRW** 발행 + 실시간 PoR. 설계 관찰:

- 부채 = 발행 잔액(단일 집계 숫자, ₩124억). **per-holder 트리 없음.**
- 준비금 = 현금 + 단기 국고채(≤1년) + 국채 RP, **발행잔액 105% 초과담보.**
- 증명 = **준비금 머클루트를 30초마다 재계산** → ZK PoR, 브라우저 검증,
  **BTC 영수증 앵커링.**
- 키 = 수탁(자금이동) 키와 분리된 **2-of-3 MPC 증명 쿼럼**(최소권한).

→ 이 데모는 정확히 **자산측 PoR 콘솔** = 엔진이 안 다루는 반쪽. 데모의
머클루트는 *준비금*(자산) 트리이지 엔진의 *계정*(부채) 트리가 아니다. 즉
두 시스템은 솔벤시의 **반대쪽 변**을 다룬다.

---

# 2. 핵심 통찰 — 메커니즘 ≠ 의미

> **커널 함수는 자기가 무엇을 커밋하는지 모른다. "의미"는 오직 모델의
> `Define` 안에만 산다.**

이 분리가 2-기둥을 자연스럽게 만든다. 코드가 이를 자백한다:

- `core/kernel/merkle.go::VerifyMerkleProof` — `node` 가 유저 계정인지 수탁
  포지션인지 모름. 그냥 field element 를 트리 경로로 압축. *"Universal across
  all solvency models."*
- `core/kernel/commitment.go::ComputeFlatUint64Commitment` — 주석: *"Each
  solvency model decides which fields go into `flatValues`."* `{Equity,Debt}`
  든 `{현금액,만기}` 든 모름.
- `core/kernel/commitment.go::BatchCommitment` — 주석: *"Models vary in
  *what* beforeCexCommit/afterCexCommit commit to, but the batch-commitment
  shape itself is invariant."* "before/after 루트 2 + 집계 2" 구조는 generic;
  `Cex` 라는 *이름*만 PoL-flavored.

**결론**: `core/kernel` 은 *이미* 의미-중립 커널이다(단어만 PoL 냄새).
"추출"이 아니라 **공식화 + 이름 정리**다.

---

# 3. 커널 경계

## 3.1 `core/kernel` — 이미 공유 커널

4개 PoL 모델 + `core/alpha` 가 전부 `core/kernel` 을 import 한다. 의존성도
거의 깨끗 — **유일한 누수**: `core/kernel/merkle.go → core/spec.AccountTreeDepth`
(트리 depth 상수). depth=28 은 *의미*가 아니라 *용량 선택*이다(PoA 는 얕은
트리면 충분). → 상수를 커널로 옮기거나 shape 파라미터화하면 커널이 PoL-중립.

## 3.2 c4 의 두 겹 — claim vs mechanism (가장 중요)

t1 `Define` 꼬리의 RLC(random linear combination) 코드가 c4다. 두 층이다:

| 층 | 내용 | 누가 원하나 |
|---|---|---|
| **c4-claim** | `발표집계 == 커밋된 조각들의 정직한 합` | PoL·PoA **둘 다** |
| **c4-mechanism** | 랜덤챌린지 거듭제곱으로 *많고 희소한* per-user 기여를 scatter-add 검증 | **PoL만** (유저 수백만, 자산 희소) |

PoL 이 무거운 RLC 를 쓰는 이유는 유저가 매우 많고 각자 자산 일부만
건드려서다. **PoA 의 준비금 구성 = 포지션 몇 개(작고 dense)** → RLC 불필요,
직접합 `Σ ValuedAmount == 발표준비금` 한 줄이면 c4-claim 충족.

> **교훈: PoA 는 커널 원시연산(merkle·commitment·batch-commitment·valuation)을
> 재사용하되, t1 의 `Define` 을 끌어오지 않는다. PoA `Define` 은 t1 보다
> 훨씬 단순하다.** 이것이 "기둥 분리"가 부담이 아닌 이유.

## 3.3 커널/계약 경계 (S1 결과 — 원안 정정)

원안(§ 초안)은 `price.go`/`batch_shape.go` 도 커널로 올리려 했으나, **S1 실행 중
정정**: `batch_shape.go` 의 `BatchShape{AssetCountTier, UsersPerBatch}` 는
`UsersPerBatch` 가 PoL 개념이라 **PoL-shaped**다(PoA 는 자기 `ReserveShape` 를
S2 에서 가짐). 그리고 `core/spec` 은 *이미 양 기둥이 공유하는 frozen 계약*이라
거기서 빼낼 실익이 적고 ripple 만 크다. → **price/shape/value-scale 은
`core/spec` 에 둔다**(공유 선언 계약). 커널 = `core/kernel`(회로 원시연산)만.

| 파일 | 분류 (S1 확정) | 근거 |
|---|---|---|
| `merkle.go`·`commitment.go`·`cmp.go`·`arithmetic.go`·`poseidon/` | **커널 `core/kernel`** | 회로 원시연산. 의미-중립(S1 = core/spec-free) |
| `price.go` (ValueScale, PriceScaleProvider) | **공유 `core/spec`** | 양 기둥 import. 안 옮김(frozen 계약, 실익 적음) |
| `batch_shape.go` (`BatchShape`) | **PoL `core/spec`** | `UsersPerBatch` = PoL-shaped. PoA 는 별도 `ReserveShape`(S2) |
| `constants.go` (`AccountTreeDepth`, `TierCount`) | **PoL `core/spec`** | 커널에서 **파라미터화로 분리**(depth = caller 의 `len(proofSet)`); 상수 자체는 PoL |
| `solvency_models.go`·`insolvent.go`·`catalog.go`·`identity.go`·`constraint_id.go` | **PoL/공유 `core/spec`** | 솔밴시 카탈로그·계정 의미·ID 규약 |

→ 두 축 깔끔: **`core/kernel`(회로 원시연산) ⟂ `core/spec`(공유/PoL 선언 계약)**.
PoA 는 `core/kernel` + `core/spec`(공유분)을 import하고 자기 reserve 타입을 새로 둔다.

**✅ S1 landed**: ① `merkle.go` core/spec 디커플(depth 파라미터화) ② `core/circuit`
→ `core/kernel` 물리 rename(29 import + alias 정리) ③ `AccountIndexToMerkleHelper`
→ `IndexToMerkleHelper` · `BatchCommitment` 파라미터 generic(Cex→Agg). **PoL 4모델
r1cs byte-identical 검증**(t1 sha256 `a2958c1b…edc661c`, NbC 30018/42370/119722/268065).

---

# 4. 두 기둥 나란히

## 4.1 커널 위에 각 기둥이 공급하는 의미

| 커널 원시연산 | PoL(t1)이 공급 | PoA 가 공급 |
|---|---|---|
| 트리 leaf (c1) | `Poseidon(AccountID, Equity, Debt, 0, 자산commit)` = **부채 계정** | `Poseidon(수탁ID, 평가액, 상품종류, 원금, attestation해시)` = **자산 포지션** |
| commitment (c2) | `{Index, Equity, Debt}` packing | `{종류, 원금, 만기}` packing |
| batch-commit (c3) | 스냅샷마다 계정트리 before→after | **epoch(30초)마다 준비금트리 before→after** |
| 합등식 (c4-claim) | `발표부채 == Σ유저` (무거운 RLC) | `발표준비금 == Σ평가액` (**직접합, RLC 없음**) |
| 비교 (cmp) | per-user `Debt ≤ Equity` | **평가 haircut + 커버리지 `Σ평가 ≥ 발행량`** |
| 평가 scale (price) | `Σ equity×basePrice` | `원금 × haircut(종류)` (국고채 par, 105%) |

## 4.2 PoA leaf 스키마 (제안)

```
ReserveLeaf = Poseidon(
    CustodianID,        // 어느 은행/수탁 계정
    ValuedAmount,       // haircut 적용 평가액 (ValueScale 단위)
    InstrumentClass,    // 현금 / 국고채≤1y / 국채RP (enum)
    RawAmount,          // haircut 이전 원금 (감사용)
    AttestationCommit,  // 오프체인 attestation(은행 잔고 서명) 해시
)
```

`AttestationCommit` 슬롯이 회로 안의 평가액을 회로 밖 attestation(은행 API
서명 등)에 바인딩하는 앵커다 — 회로는 "산술", attestation 은 "그 숫자가
진짜".

## 4.3 PoA `Define` 골격 (t1 의 ~1/5)

```
for each 수탁포지션:
    (c1) VerifyMerkleProof(reserveRoot, leaf, ...)              ← 커널 그대로
    평가:  ValuedAmount == haircut(InstrumentClass) × RawAmount    ← PoA 신규(reserve_model)
직접합:   발표준비금 == Σ ValuedAmount                            ← c4-claim, RLC 불필요
커버리지: 발표준비금 ≥ issuance   (issuance = public input)        ← PoA 신규(또는 alpha)
(c3) reserveRoot before→after 체이닝                              ← 커널 그대로
```

발행량(issuance)은 **public input**(M8 §4 param-as-public-input)으로 들어와
verifier 가 본다 → 외부에서 온체인 `totalSupply` 와 대조(ⓑ). 준비금 숫자의
진실성(ⓐ)은 `AttestationCommit` + attestation 번들이 짊어진다.

---

# 5. 운영 cadence vs transition — 둘은 다르다 (결정5 정정)

처음엔 "epoch = Profile 사안"으로 뭉뚱그렸으나, **두 개념은 분리된다**:

| 개념 | 소속 | 이유 |
|---|---|---|
| **Cadence** (재증명 *빈도*: 30s vs 24h) | **Profile/runtime** | 얼마나 자주 다시 증명하느냐 = deployment 결정. 증명 *내용*은 안 바뀜 |
| **Transition/연속성** (before→after 루트 체인) | **모델** | 스냅샷-only 는 그 사이 *drain-and-refill*(window-dressing)을 못 막음. before→after 를 끊김 없이 체인해야 연속·tamper-evident 한 준비금 이력 — PoL 의 `BatchCommitment(before,after,…)` 와 동일 구조 |

→ **transition 은 PoA 모델에 포함**(PoL 대칭). runtime 인 건 cadence(빈도)뿐.
PoL 회로=거대(증명 수 분→24h 배치) / PoA 회로=초소형(증명 1초 미만→30s 가능)는
cadence 차이일 뿐. **커널은 단일 유지**, cadence 분리는 profile/ops.

transition 의 두 깊이(poa.t1 스코프는 §10):

- **A. shape + off-circuit 체이닝** — 회로가 before/after 루트를 public 으로 노출,
  verifier 가 epoch 간 `beforeRoot_{n+1}==afterRoot_n` 대조. 저렴. → **poa.t1 포함**.
- **B. in-circuit 델타 검증** — 변화 자체의 정당성(서명 입출금·인가 수탁자만)을
  회로 안에서. 트리/Merkle proof 필요 → **후속**(위협모델 요구 시; 결정1 재논의).

---

# 6. S0 가 lock 하는 세 결정

1. **커널 네이밍/경계** (S1 확정): `core/circuit`→`core/kernel` rename + `Account*`
   함수 generic화 + `AccountTreeDepth` 디커플(파라미터화). **price/shape/value-scale
   은 `core/spec` 유지**(공유 frozen 계약; `batch_shape` 는 PoL-shaped). 의미 변화 0
   → PoL r1cs byte-identical(검증됨).
2. **PoA 는 커널 재사용 + 자기 `Define` 신작**: c1/c2/c3/평가 재사용,
   **c4-mechanism(RLC) 은 안 씀**(작고 dense). PoL 의 `Define` 을 끌어오지 않음.
3. **런타임 분리 = Profile 사안**: 커널은 단일, epoch vs 배치는 deployment.

이 셋이 G23 게이트의 lock 내용이다.

---

# 7. 절대 불변식 + Do-Not

## 7.1 불변식 — PoL r1cs byte-identical

> **PoL 4모델의 r1cs sha256 이 byte-identical 로 유지돼야 한다.**

차용 Binance audit 의 lock 이자 M8 manifest 앵커(T1 = `d2df98c8…`,
`docs/04-solvency-models.md §10`; t4 manifest = `85cda088`,
`docs/M8_*`). 커널 공식화가 순수 인식 + 상수 이동이면 컴파일된 회로가 안
바뀌므로 안전하나, **모든 단계에서 PoL r1cs 해시 unchanged 를 검증**하는
것이 게이트 통과 조건이다.

## 7.2 Do-Not

- **PoA 를 PoL 카탈로그에 가짜 `L[k]` 로 욱여넣지 말 것** — leaf 가 의미
  없는 `TotalDebt` 슬롯을 들고 다니고 "발표부채 대조" 시맨틱이 왜곡됨.
  t1 재활용이 아니라 오용.
- **c1~c4 를 다 버린 free-floating new_base 를 만들지 말 것** — 커널·인프라
  (M7 ceremony / M4 GPU / verifier) 재사용을 잃어 이 엔진을 쓸 이유가 사라짐.
- 올바른 길 = **"커널을 공유하는 두 번째 소비자."**

---

# 8. 단계 계획 (M9)

| 단계 | 내용 | 코드/r1cs |
|---|---|---|
| **S0** ✅ | 게이트 비준 — 본 doc + 로드맵 G23/M9 + 01/02 callout | landed (코드 0) |
| **S1** ✅ | 커널 공식화 — `merkle.go` core/spec 디커플(depth 파라미터화) + `core/circuit`→`core/kernel` rename + `Account*`→generic 네이밍 (price/shape 는 `core/spec` 유지, §3.3) | landed; **PoL 4모델 r1cs byte-identical 검증** |
| **S2** ✅ | PoA 회로 골격 landed — **poa.t1 = `core/reserves/t1_simple_reserve/`** {spec,circuit}: leaf + reserveRoot fold + 직접합 + 커버리지(base) + alpha seam(noop zero-cost) + transition-shape statement. **NbConstraints=3513, PoA 첫 r1cs `8b121adf…`**; PoL r1cs 불변 확인. 상세 §10 | landed (신규 회로) |
| **S3** ✅(부분) | poa.t1 host — `host/reserve.go`(host==circuit leaf·fold·BatchCommitment) + `BuildAssignment` + e2e(valid coverage prove+verify / over-issued reject). **snapshot CSV 파서 = 후속** | host (Groth16 재사용) |
| **S4** | ceremony/keygen — reserve shape keygen, 키네이밍 `zkpor.reserve.<…>`, M7 MPC + M4 GPU 재사용 | keygen 확장 |
| **S5** | e2e + manifest — PoA prove/verify smoke, PoA r1cs baseline, tamper fixture | 테스트 |

---

# 9. Open questions

| ID | 질문 | 정할 시점 |
|---|---|---|
| ~~Q-M9-1~~ **resolved (S1)** | 커널 경계 = `core/kernel`(회로 원시연산)만; `price`/`batch_shape`/value-scale 은 `core/spec`(공유 frozen 계약) 유지 — `batch_shape` 는 PoL-shaped, PoA 는 별도 `ReserveShape`. §3.3. | ✅ S1 |
| ~~Q-M9-2~~ **resolved (§10)** | PoA = PoL 대칭 **카탈로그**; rule-of-three 는 *구현*에 적용 → **지금 poa.t1(`t1_simple_reserve`)만**, t2+(haircut, iMKRW)는 후속. 카탈로그 *구조*는 처음부터 대칭. | ✅ S2 lock |
| ~~Q-M9-3~~ **resolved (§10)** | poa.t1 = **트리/Merkle proof 없음** — N 포지션 전부 in-circuit, reserveRoot **fold**. 트리는 transition 깊이 B(§5) 원할 때만 재등판. | ✅ S2 lock |
| Q-M9-4 | issuance 입력 신뢰 경로 — 온체인 `totalSupply` 대조(ⓑ)를 verifier 측 어떻게 강제할지(엔진 밖 절차). | S3 |
| Q-M9-5 | (정정 §5) cadence(빈도)=Profile, transition=모델로 분리됨. **잔여** = 30s epoch profile 형태(PoL 배치와 공존/분리 운영) + transition 깊이 B 채택 시점. | S2 이후(별 슬라이스) |
| Q-M9-6 | 외부 audit — PoA 회로는 PoL 차용 audit 밖 → 신규 audit scope manifest 필요(M6 패턴 재사용). | S5 |

---

# 10. S2 설계 lock — poa.t1 (`t1_simple_reserve`)

S2 진입 전 확정(2026-06-30, `/debate`). PoA 기둥의 **leaf · public statement ·
확장 seam** 을 여기서 동결한다 — 이후 변경은 ceremony·audit 재실행(versioned change).

## 10.1 PoA = 카탈로그 (PoL 대칭), poa.t1 먼저

PoA 도 PoL(pos)처럼 **모델 카탈로그**. 축 = 준비금 평가 복잡도:

| | PoL (pos) | PoA (poa) | 평가 |
|---|---|---|---|
| **t1** | `t1_simple_margin` (haircut 없음) | **`t1_simple_reserve`** (현금 1:1, haircut 없음) | ValuedAmount = Amount |
| t2 | `t2_static_haircut_margin` | `t2_static_haircut_reserve` (class별 정적 haircut) | ← **iMKRW 데모** |
| t3 | `t3_tiered_haircut_margin_1pool` | `t3_*_reserve` (만기-tiered haircut) | 만기 곡선 |

- **지금은 poa.t1 만 구현.** t2+ 는 실수요 시(rule-of-three 는 *구현*에 적용; 카탈로그 *구조*는 처음부터 대칭).
- **iMKRW 데모(현금+국고채+RP, 105% 초과담보) = poa.t2.** t1(단순)→t2(haircut)은 PoL t1→t2 진행과 동일.

## 10.2 네이밍 (PoL 컨벤션, 충돌 없음)

| 항목 | PoA |
|---|---|
| 기둥 디렉터리 | `core/reserves/` (⟂ `core/solvency/`) |
| 모델 디렉터리 | `core/reserves/t1_simple_reserve/` |
| 모델 ID | `t1_simple_reserve` |
| 키 파일 | `zkpor.t1_simple_reserve.<shape>` |

접미사 `_reserve` vs `_margin` 이 구분 → **키 포맷 변경 0, PoL 키 무영향.** 별도 `poa.`
프리픽스 안 씀(PoL 이 프리픽스 없어 비대칭 회피).

## 10.3 poa.t1 회로 spec (동결)

- **포지션 leaf** = `Poseidon(CustodianID, Amount, AttestationCommit)` — cash-only 3-input
  (haircut/InstrumentClass 는 poa.t2 도입). `AttestationCommit` = 회로 밖 은행 attestation
  해시 앵커(ⓐ). `CustodianID` = 라벨/후속 선택공개용.
- **Merkle proof 없음** (Q-M9-3): N 포지션을 전부 in-circuit 으로 받아 reserveRoot 를 **fold**.
  `kernel.VerifyMerkleProof` 미사용(소수·dense). 트리는 transition 깊이 B(§5) 원할 때만 재등판.
- **transition-shape statement** (결정5):
  `public = kernel.BatchCommitment(beforeReserveRoot, afterReserveRoot, beforeIssuanceCommit, afterIssuanceCommit)`
  — PoL 4-input 형태와 동일(**S1 generic `BatchCommitment` 재사용**). 깊이 A(off-circuit 체이닝)까지.
- **커버리지 = base mandatory** (결정4, PoL c4 대칭): after-state 에서 `afterTotalReserve ≥ afterIssuance`.
- **alpha seam** (PoL M8 대칭): `ConstraintModule` + 모델-typed `ConstraintContext`(포지션·
  totalReserve·issuance·rangechecker read-only) + `Alpha alpha.AlphaInputs` + `SetConstraintModule`
  + Define 끝 hook + `noop` zero-cost 가드. `core/alpha` SDK 재사용; PoA universal base 는
  reserve-flavored(PoL debt-cap 모듈은 안 붙음 = 정상).

Define 골격:

```
① afterReserveRoot   = fold(Poseidon(leaf_i))                  (kernel poseidon)
② afterTotalReserve  = Σ Amount_i                              (직접합, RLC 없음 — §3.2)
③ afterTotalReserve ≥ afterIssuance                            (kernel AssertLessOrEqual) ← base
④ BatchCommitment   == kernel.BatchCommitment(before/after…)   (public 바인딩, PoL 대칭)
⑤ ConstraintModule hook (nil/noop = zero-cost)                 ← alpha
```

(beforeReserveRoot·beforeIssuance 은 witness→public commitment; 연속성 체인은 off-circuit =
verifier 가 epoch 간 root 대조. in-circuit 델타 검증은 깊이 B = 후속.)

## 10.4 디렉터리 (PoL 대칭)

```
core/reserves/t1_simple_reserve/
  spec/    : ReservePosition, ConstraintModule + ConstraintContext, witness 타입
  circuit/ : Batch 회로(위 Define) + types + setup_test(PoA 첫 r1cs baseline + noop zero-cost 가드)
  host/    : (S3) leaf hash, witness builder, prover/verifier runner
```

## 10.5 불변식 & 후속

- 신규 회로 → **PoL 4모델 r1cs 불변**(core/reserves 는 PoL 과 독립; 자동 충족).
- **leaf·statement 는 본 §10 에서 동결** — 변경 = poa.t1 ceremony 재실행.
- 후속(별 슬라이스): leaf 통일(PoL R6식 unified shape) · multi-token issuance · transition 깊이 B
  (트리 재도입) · 카탈로그 poa.t2(haircut, iMKRW) · cadence profile(30s epoch).

**✅ S2 landed** (2026-06-30): `core/reserves/t1_simple_reserve/{spec,circuit}` —
`BatchReserveCircuit`(leaf=`Poseidon(CustodianID,Amount,AttestationCommit)`,
balanced Merkle fold, 커버리지 base, transition-shape `kernel.BatchCommitment`,
model-typed ConstraintModule+ConstraintContext+noop). **NbConstraints=3513**,
**PoA 첫 r1cs sha256 = `8b121adf42bf09132ba8e57fe416785c72f30c53e6cb8674e8dd6386514a7a84`**
(audit-lock 후보 — PoL t1 `d2df98c8` 대응), coefficients `f72b4ea7…`. noop zero-cost
통과(3513==3513). **PoL 4모델 r1cs 불변 확인**(t1 `a2958c1b…`). host/snapshot = S3.

**✅ S3 (poa.t1 host) landed** (2026-06-30): `core/reserves/t1_simple_reserve/host/` —
`reserve.go`(host Poseidon leaf·balanced fold·BatchCommitment, **byte-identical to
circuit**) + `BuildAssignment` + e2e `prover_e2e_test.go`(valid coverage
prove+verify 통과 → host root/commitment가 회로와 일치 실증; over-issued = Prove에서
거부). snapshot CSV 파서 = 후속.

**✅ poa.t2 (`t2_static_haircut_reserve`) landed** (2026-06-30, 병행): poa.t1 +
per-position `HaircutBp`(basis points, **≤10000 cap**) + `ValuedAmount =
Amount×HaircutBp/10000`(`kernel.CheckedDivByConstant`, floor=보수적/안전 방향) +
커버리지 `Σ ValuedAmount ≥ issuance`. leaf = `Poseidon(CustodianID, Amount,
HaircutBp, AttestationCommit)`(4-input). **NbConstraints=3709**, r1cs
`4a1601f882958f32cbf9e1da900464d19ebc2273f3157e94e8ee8462a8baa1b4`, noop zero-cost
통과. **iMKRW 데모(현금+국고채+RP haircut) 충족 모델.** PoL r1cs 불변(독립 패키지).
