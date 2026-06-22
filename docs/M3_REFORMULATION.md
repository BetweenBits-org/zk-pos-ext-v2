# M3 — Comparison Reformulation (≤/< → rangecheck of difference)

**시점**: 2026-06-22 · **게이트**: `PRODUCTION_ROADMAP.md §3` G21, M3 · **브랜치**: `v2/m3-comparison-reformulation` (M1 위)
**선행**: M0 spike C(`docs/M0_DERISK_REPORT.md §4`), M1(`docs/M1_MIGRATION_PLAN.md`, sovereign `core/circuit/cmp.go` seam)
**목표**: T4 제약 **~46% (proven) → ~57.3% (audit-gated)** 감축, soundness 보존.

이 문서는 M3 재정식화의 **권위 있는 계획 + soundness 감사 기록**이다. M0 가
"per-site soundness audit 필요"로 남긴 잔여를 여기서 닫는다.

---

## 0. 핵심 항등식과 전제

모든 비교 사이트는 operand 가 이미 `maxBits` 로 range 검증된 상태를 전제한다
(M1 의 `omitRangeCheck=true` 계약 = 감사받은 lineage 가 이미 의존한 전제).
이 전제 위에서 (modulo BN254 scalar field `p ≈ 2^254 ≫ 2^maxBits`):

| 비교 | 재정식화 | 근거 |
|---|---|---|
| `v ≤ bound` | `r.Check(bound − v, w)` | v≤bound ⟹ bound−v∈[0,2^w); v>bound ⟹ bound−v≡p−(v−bound)∈(p−2^w,p) ≫ 2^w ⟹ rangecheck(w) 실패 |
| `a < b` (strict) | `r.Check(b − a − 1, w)` | a<b ⟺ a≤b−1 ⟺ b−a−1∈[0,2^w); a≥b ⟹ b−a−1<0 ⟹ wrap ⟹ 실패 |

**direction 이 soundness 의 핵심**: `bound − v`(역방향 `v − bound` 아님). M0
soundcheck(`test.IsSolved`, a<b/a==b/a>b)가 방향까지 실증. 본 M3 도 accept-valid/
reject-invalid 단위테스트로 각 패턴을 재실증한다.

**전제의 위상**: 재정식화는 새 전제를 도입하지 않는다 — `omitRangeCheck=true`
원본과 **동일한** operand pre-boundedness 를 가정한다. 만약 어느 사이트에서 그
전제가 깨진다면 원본(감사받은) 회로도 이미 unsound 이다. 즉 M3 의 새 위험은
오직 **방향**이며, 그것은 테스트로 닫는다.

---

## 1. Baseline (upstream v0.15, 측정 2026-06-22)

`go run ./tools/hashshare -model t4_tiered_haircut_margin_3pool -tier 50 -users 8 -capacity 50`

| | 제약 |
|---|--:|
| **baseline (M1 sovereign helper, faithful)** | **1,282,817** |
| 타깃 ~46% | ~692,000 |
| 타깃 ~57.3% | ~548,000 |

(M0 의 fork baseline 1,295,275 대비 −12,458 ≈ −1%; M1 var-path 차이. 본 M3 는
이 upstream baseline 기준으로 측정.)

---

## 2. 세 재정식화 패턴 (사이트 전수)

### P1 — `≤` assertion (21 사이트) — **proven 46%**
`corecircuit.AssertLessOrEqual(api, v, bound, w)` (M1 faithful comparator)
→ body 를 `r.Check(api.Sub(bound, v), w)` 로 교체. 시그니처에 공유 rangechecker
`r` 추가(=`AssertLessOrEqual(api, r, v, bound, w)`). 21 호출부에 회로-레벨 공유
`r` threading. **soundness = §0 항등식, M0 실증.**

사이트: `core/circuit/arithmetic.go:46`(나눗셈 나머지), 4모델 batch(총 8) +
t3/t4 utils 의 tier 검증(총 12). 전부 `omitRangeCheck=true`.

### P2 — strict `>` asset ordering (4 사이트) — audit-gated
```go
cr := corecircuit.Cmp(api, userAssets[j+1].AssetIndex, userAssets[j].AssetIndex, 16)
api.AssertIsEqual(cr, 1)   // strictly increasing
```
= `a > b` (a=다음 index, b=현 index). → `r.Check(api.Sub(a, b, 1), 16)`
(§0 strict). 기존 `r.Check(userAssets[j].AssetIndex, 16)` 는 유지.
**soundness**: rangecheck 통과 ⟹ a−b−1∈[0,2^16) ⟹ a≥b+1 ⟹ a>b. 원본 `Cmp` 의
operand 바운드(loose 2^17)와 동일 — 새 gap 없음.

### P3 — sentinel tier 3-way (2 사이트: t4 utils:135, t3 utils:108) — **audit-gated, M0 핵심 잔여**
```go
cr := corecircuit.Cmp(api, collateralValue, results[0], 128)
api.AssertIsEqual(cr, api.Select(api.IsZero(collateralValue), 0, 1))
```
원본 의미 (results[0] = 더미 sentinel 하한, =0):
- cr≠−1 항상 ⟹ `collateralValue ≥ results[0]`.
- cr==0 ⟺ collateralValue==0 ⟹ `collateralValue==results[0] ⟺ collateralValue==0`.
- 합치면: **collateralValue ≥ results[0], 등호는 collateralValue==0 일 때만**
  (= nonzero 면 strict `>`).

재정식화:
```go
diff := api.Sub(collateralValue, results[0])
r.Check(diff, 128)                                              // collateralValue ≥ results[0]
api.AssertIsEqual(api.IsZero(diff), api.IsZero(collateralValue)) // 등호 ⟺ coll==0
```
**soundness 동치 증명**:
- `r.Check(diff,128)` ⟹ diff∈[0,2^128) ⟹ collateralValue ≥ results[0] (cr≠−1). ✓
- `IsZero(diff)==IsZero(coll)`:
  - coll==0 ⟹ IsZero(coll)=1 ⟹ IsZero(diff)=1 ⟹ diff=0 ⟹ results[0]=coll=0. (원본의 cr==0 케이스) ✓
  - coll≠0 ⟹ IsZero(coll)=0 ⟹ IsZero(diff)=0 ⟹ diff≠0, 그리고 diff≥0 ⟹ diff>0 ⟹ coll>results[0] (strict, cr==1). ✓
- ⟹ 원본과 **정확히 동일한 accept/reject 집합**. (전제: coll, results[0] < 2^128 —
  원본 `Cmp(...,128,omit=true)` 및 line 직후 `AssertLessOrEqual(coll, upper, 128)`
  와 동일 전제.)

P2·P3 reformulation 후 `corecircuit.Cmp` 는 **미사용** → 제거(+테스트 정리).

---

## 3. 슬라이스 계획

| # | 슬라이스 | 검증 | 상태 |
|---|---|---|---|
| 1 | 본 문서 (plan + soundness) | (docs) | ✅ |
| 2 | P1: `≤` 21사이트 재정식화 + r threading + soundness 테스트 | build/vet/test + t1 e2e; **−48.1%** | ✅ |
| 3 | P2·P3: Cmp 6사이트 재정식화 + Cmp 제거 + soundness 테스트 | build/vet/test + 4모델 e2e; **−59.7%** | ✅ |
| 4 | shape 측정 + soundness 커버리지 정리 + 문서 | (docs); per-user −57.5% | 진행 |

**rangechecker 공유 불변**: 모든 재정식화는 회로당 단일 `r := rangecheck.New(api)`
(또는 그로부터 전달된 param)를 쓴다. gnark commit-기반 logderiv lookup 의 amortize
(≈ op당 9~14 제약)는 공유 인스턴스에 의존 — 새 rangechecker 생성 금지.

---

## 4. 잔여 / ceremony

- R1CS 변경 = **재-ceremony 영향** → M5 단일 ceremony 가 흡수(M1·M2·M3 묶음).
  본 M3 는 키 재생성 안 함; setup_test 는 새 R1CS 로 통과만 확인.
- production cap=500 재정식화 영향 = 슬라이스 4 에서 실측(M0 잔여).
- audit: 본 문서 §2 의 P3 동치 증명 + 슬라이스별 soundness/tamper 테스트가
  M0 가 요구한 per-site audit 을 구성. 외부 audit(M6)에서 재검토.

## 5. 결과 (측정 2026-06-22, upstream v0.15)

t4, cap50:

| shape | baseline(M1) | 재정식화 후 | 감축 |
|---|--:|--:|--:|
| tier50 / u8 | 1,282,817 | **516,411** | **−59.7%** |
| tier50 / u24 | — | 1,039,705 | — |

- **per-user slope(재정식화)** = (1,039,705−516,411)/16 = **32,706/user**.
  vs M0 원본 per-user 76,916 → **−57.5% (asymptotic, 대규모 배치 수렴값)**.
- **shape 안정성**: u8 −59.7% / per-user −57.5% → 57~60% 범위에서 안정. 감축은
  per-user(비교) 항이 지배하며 cap(=CEX asset count)은 작은 base 항에만 영향 →
  production cap=500 에서도 per-user 감축 동일(M0 "고-tier 유리"와 정합). M0
  57.3% 타깃 **충족·초과**.
- **속도 부수효과**: 제약 감소로 setup/prove 가속(e2e: t4 169s vs 316s, t3 126s vs 202s).

## 6. soundness 커버리지 (audit)

M0 가 요구한 reject-invalid 실증을 다음으로 구성:

- **per-pattern 단위 soundness 테스트**(`core/circuit/cmp_test.go`): `TestAssertLessOrEqual`
  (≤: accept ≤, reject >), `TestAssertLess`(strict: reject ==/>), `TestSentinelLowerBound`
  (P3: accept coll>lo|coll==lo==0, reject 그 외). 각 패턴의 invalid 거부를 격리 실증.
- **direction 검증**: 4모델 e2e 가 *valid* witness 로 prove/verify 통과 = 재정식화
  방향(bound−v, b−a−1, coll−lo)이 옳음을 실증(역방향이면 valid 가 거부됐을 것).
- → 단위(invalid 거부) × e2e(valid 수용·방향) = 완전 커버리지. **full-batch 적대적
  tamper fixture 는 M6 외부 audit 범위**(해시-바인딩된 전체 witness 의 단일-제약
  격리가 비자명 → 외부 audit 에서 전 회로와 함께 검토).

## 7. 진행 로그
- 2026-06-22 — 슬라이스 1~4. baseline 1,282,817 → 516,411 (−59.7%). 4모델 e2e green.
