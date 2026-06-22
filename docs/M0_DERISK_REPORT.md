# M0 De-risk Spike Report — v2 Sovereign Engine

**시점**: 2026-06-22 · **상태**: spike A·B·C 완료 — C 확정 46.0% 실측(패턴 soundness 실증) / 57.3% 전체 잠재
**게이트**: `PRODUCTION_ROADMAP.md §3` G21 (Engine Sovereignty Pivot) 진입점 M0
**대상 회로**: `t4_tiered_haircut_margin_3pool` (BN254, Groth16, SMT depth 28)

---

## 0. 배경 — 왜 측정부터 하나

v2 North star 의 한 축은 **Poseidon2-GKR 회로 최적화**(M3)다. 그 전제는
*"해싱이 회로 비용의 큰 덩어리이므로 GKR 로 collapse 하면 prove-COGS 가 크게
준다"*. M0 는 가드레일 **de-risk-first**("M0 전 GKR 본작업 금지")에 따라 이
전제를 **만들기 전에 측정으로 검증**하는 단계다.

3개 spike:
- **A** — T4 에서 해싱이 제약의 몇 %인가 (GKR ROI 상한).
- **B** — BN254 Poseidon2-GKR 가 production-ready 인가 (upstream gnark).
- **C** — 지배 비용(비교/rangecheck)을 줄이는 더 싼 레버가 있는가.

---

## 1. 측정 방법

- **제약 프로파일링**: gnark `profile` 패키지로 실회로를 compile 하며 제약을
  함수별 집계 → pprof `-focus` 로 부분 누적 추출. 도구 `tools/hashshare/`.
- **affine 분해**: 회로는 user 수에 정확히 affine (`total = base + perUser·U`,
  `pkg/estimate` 가 근거). 2~3점 sweep 로 base/perUser 분리 → 무거운 production
  compile 없이 외삽.
- **per-op 비용**: `tools/cmpcost/` 가 N개 동일 op 회로를 두 N 에서 compile,
  marginal slope = op당 제약.
- **upstream 비교**: `/tmp/upcmp` 임시 모듈(gnark v0.15.0 / gnark-crypto v0.20.1,
  bnb replace 없음)에서 동일 측정.

> 측정은 bnb-chain gnark v0.10 fork(현재 엔진 스택) 기준. upstream v0.15 는
> spike C 에서 별도 측정.

---

## 2. Spike A — 해시 비중

### 핵심 상수
**Merkle 경로 해싱 = 13,552 제약/user** — 엔진 상수.
- = 56 해시/user (verify 28 + update 28, depth-28 SMT) × **242 제약/2-input Poseidon**.
- tier·capacity·base 전부 무관 (base=0). 3점 sweep(u=8/16/24, 잔차 ~0) 검증.

### per-user 분해 (tier=50, cap=50)
| 항목 | per-user 제약 | 점근 share |
|---|--:|--:|
| Total | 76,916 | 100% |
| 전체 Poseidon | 18,462 | 24.0% |
| └ Merkle (GKR 타깃) | 13,552 | 17.6% |
| └ 기타 해시 (commitment·accountHash·assetId) | 4,910 | 6.4% |
| 비교·rangecheck·비트분해 | — | ~67% |

### GKR-on-Merkle ROI 상한 (Merkle 상수 ÷ production total)
| shape | total (실측, EC2 runbook) | Merkle 제약 | **Merkle %** |
|---|--:|--:|--:|
| 50_700 (tier50·user700) | 64,341,094 | 9,486,400 | **~14.7%** |
| 500_92 (tier500·user92) | 63,822,805 | 1,246,784 | **~2.0%** |

### 결론
해싱은 **비지배적**. GKR 가 노리는 Merkle 해싱은 shape 에 따라 **2~15%**.
지배 비용은 **솔밴시 산술(~67%)** 이며 GKR 무관. v2 Poseidon2 는 원조보다
싸므로 해싱 share·상한은 **더 낮아짐**(보수적 신호).

---

## 3. Spike B — BN254 Poseidon2-GKR production-readiness

### BN254 Poseidon2 (host+circuit) = READY ✅
- upstream gnark **v0.15.0** (2026-05): `std/hash/poseidon2.New(api)`,
  **BN254 widths t=4,8,12,16** (PR #1743/#1739). HANDOFF 가 우려한
  "PR #1407 = BLS12-377 only"(v0.13) 갭은 **해소**.
- → **M2 (독자 Poseidon2 stack) 는 de-risk 통과.**

### BN254 Poseidon2-GKR = 정당화 안 됨 ❌
- gnark **GKR-Hashers (#1512) 는 small field(KoalaBear/BabyBear/Goldilocks) 타깃.**
  BN254-Groth16 GKR-hashing 은 주력/문서화 경로가 아님.
- **in-circuit GKR 검증 = Groth16 에서 1M~10M 제약 고정비** (eprint 2022/1072,
  gnark GKR 기반). Fiat-Shamir 를 회로 내 해시로 치환 → 보안증명 heuristic.

### 손익분기 (spike A × B)
```
GKR 이득 = 해시개수 × 242  −  GKR검증기 1M~10M(고정)
손익분기 해시 수 = 4,100(낙관) ~ 41,300(비관)
```
| shape | 배치당 Merkle 해시 | net |
|---|--:|---|
| 50_700 | ~39,200 | 0 ~ +13% (음수 위험) |
| 500_92 | ~5,000 | ~0 / 음수 |

zkpor 는 **손익분기 언저리/아래 + BN254(small field 아님)** → GKR 가 빛나는
두 조건(수백만 해시 배치 / small field) 모두 빗나감.

### 결론
**M3 (Poseidon2-GKR) 는 de-risk 미통과.** ROI 상한 modest 인데 메커니즘
고정비가 그걸 상쇄/역전.

---

## 4. Spike C — 비교자 비용 & 더 큰 레버

### 발견 1 — 라이브러리 교체는 레버 아님 (~3%)
| op (1회) | bnb fork(현재) | upstream v0.15 cmp |
|---|--:|--:|
| 64bit ≤ | 67 | 65 |
| 16bit < | 21 | 19 |
| rangecheck 64 | 9 | 9 |

64bit 비교는 양쪽 다 ~65 제약(비트분해 하한). **M1 "비교자 재구현"은 COGS
목적으론 무의미**(주권/upstream 이전 목적은 유효).

### 발견 2 — 진짜 레버: 비교 → 차이의 rangecheck
`rangecheck`(9) 가 `comparator`(67) 보다 7배 싸다. 그리고 동치:
> **`a ≤ b` ⟺ `rangecheck(b−a, w)`** (a,b 가 이미 w-bit 검증된 경우; T4 는 `r.Check` 보유)

| 연산 | 현재 comparator | rangecheck(차이) | 절감 |
|---|--:|--:|--:|
| 64bit ≤ | 67 | **9** | 7.4× |
| 128bit ≤ | 131 | **14** | 9.4× |
| 16bit < | 21 | ~9 | 2.3× |

### COGS 추정 (T4 cap50/u8, total 1,295,275)
| 비교 함수 | 누적 제약 | share |
|---|--:|--:|
| `AssertIsLessOrEqualNOp` (64/128bit) | 686,198 | 53.0% |
| `CmpNOp` (16bit) | 167,832 | 13.0% |
| (순수 rangecheck) | 14,758 | 1.1% |

→ 재정식화로 **~53% 제약 감축 추정**. shape 안정적(고-tier 에서 더 유리,
GKR 과 반대).

### 확정 측정 (실제 재정식화 → 재프로파일, tier50/u8/cap50)
T4 의 비교를 `r.Check(api.Sub(b,a), w)` 로 재정식화 후 재compile:

| | 제약 | 감축 |
|---|--:|--:|
| baseline (원본) | 1,295,275 | — |
| 9개 재정식화 (clean ≤ / strict <) | 699,312 | **46.0%** |
| 10개 (조건부 `CmpNOp` 포함) | 552,957 | **57.3%** |

### empirical soundness (test.IsSolved)
재정식화 패턴(`≤`, strict `<`)을 원본 comparator 와 동일 입력으로 비교:

| 입력 | 기대 | orig | reform |
|---|---|---|---|
| a<b (5,10) | accept | accept | accept |
| a==b (10,10) | ≤ accept / < reject | 일치 | 일치 |
| a>b (10,5) | reject | reject | reject |

→ **모든 케이스 orig=reform 일치 (ALL EQUIVALENT & CORRECT).** 위험이 사는
변환 패턴(무효 a>b 를 거부)이 sound 함을 실증. (가능했던 방향 오류 `a−b` 라면
유효 케이스에서 음수→wrap→거부됐을 것 — 통과가 방향까지 입증.)

### 결론
- **46.0% = soundness-검증된 보수 수치** (9개 사이트, 패턴 등가성 실증).
- **57.3% = 전체 잠재력** (조건부 `CmpNOp` utils:135 포함). 단 그 3-way 패턴은
  `CmpNOp` 반환 규약 의존 → **별도 per-site audit 필요**(이번 soundcheck 미포함).
- T4 smoke(compile+Setup) 통과. 측정 후 audited 회로 **revert**(R1CS 변경 =
  ceremony 영향, 단발 commit 금지).

비교 재정식화는 **GKR 대비 모든 축에서 우위**(§5)이며 **46% 실측 + 패턴 soundness
실증**(전체 57%). audited 채택 전제: (a) 조건부 `CmpNOp`(135) per-site audit
(b) 통합 tamper fixture (c) per-site soundness audit (d) 재-ceremony.

---

## 5. 종합 — 레버 비교

| | GKR (M3) | **비교 재정식화** |
|---|---|---|
| COGS 감축 | ≤15%, net 0~13% | **46% 실측 / 57% 전체** |
| shape 의존 | 큼 (500_92 ~2%) | 안정적, 고-tier 에 유리 |
| 메커니즘 | 새 proof system + 1-10M 고정비 | 순수 회로 refactor |
| BN254 준비도 | 불확실(small-field 타깃) | 표준 기법, 즉시 |
| 보안 | heuristic Fiat-Shamir | 기존과 동일 soundness |

**M0 판정**:
1. **M2 (BN254 Poseidon2)** — 유지, ready.
2. **M3 (Poseidon2-GKR)** — **de-risk 미통과, deprioritize 권장.**
3. **신규 레버 — 비교 재정식화** — GKR 대비 ~4× COGS, 별도 최적화 트랙 후보.

> de-risk 의 성과: GKR 삽질을 막았을 뿐 아니라, 측정으로 **더 크고 안전한
> 레버**를 찾았다.

### 5.1 최적화 축 분리 — Poseidon2/v0.15 ≠ COGS 레버

`prove-COGS = (회로 제약 수) × (제약당 prove 비용)`. 세 레버는 직교 축이다:

| 레버 | 축 | 효과 | gnark 버전 의존 |
|---|---|---|---|
| **비교 재정식화** | 회로 제약 수 | **~46-57% ↓** | **무관** (현 bnb 스택에서 측정) |
| **GPU 영구통합 (M4)** | 제약당 비용 | ~2-5× ↓ | upstream 전제 |
| **Poseidon2 / upstream v0.15 (M1·M2)** | 주권·보안·GPU 인에이블러 | **COGS ~중립** | — |

**Poseidon2 R1CS 보강 측정**: upstream v0.15 `poseidon2.New`(Merkle-Damgard, 2-input)
= **372 제약/해시** vs 원조 Poseidon **242** → **Poseidon2 는 Groth16/R1CS 제약을
줄이지 않는다**(sbox 가 R1CS 지배, MDS 선형층은 이미 ~공짜). Poseidon2 의 이득은
host 속도·PLONK/AIR·small-field/GKR 이지 BN254-R1CS COGS 가 아님.

**v0.15 이전은 COGS 와 무관하게 필연**: ① 보안권고 remediation(stale bnb fork =
미패치 GHSA) ② GPU path(icicle v3 = upstream 전제) ③ 주권(원조 Poseidon 부재 →
독자 Poseidon2). 세 동인이 각각 독립적으로 upstream 이전을 강제.

**번들링**: M1(v0.15)→M2(Poseidon2)→M5(재-ceremony)는 보안·GPU·주권 때문에 어차피
1회 재플랫폼이며, **비교 재정식화(M3)를 동일 ceremony 에 흡수**하면 별도 ceremony
비용 0 으로 ~50% COGS 를 덤으로 얻는다. = *필연적 v0.15 재플랫폼에 COGS 레버 동승.*

---

## 6. 미결 / 후속

- **spike C 확정 (완료)**: 9/10 → **46.0%**(패턴 soundness 실증), 10/10 →
  **57.3%**. **잔여**: 조건부 `CmpNOp`(135) per-site audit; 통합 tamper fixture;
  production(cap=500) 재정식화 영향 실측; "원조 Binance 가 왜 안 했나"
  (commit-기반 lookup rangecheck 최신성) 확인.
- **로드맵 반영**: M3 재고 + 비교 재정식화 트랙 신설은 **G21 게이트 결정** →
  단발 결정 금지, 사용자 승인 후 `PRODUCTION_ROADMAP.md` 반영.
- all-Poseidon% 의 cap=500 base 보정(미측정, Merkle 결론엔 무관).

---

## 7. 재현

도구(미커밋, ops/측정): `tools/hashshare/`, `tools/cmpcost/`, `/tmp/upcmp` (upstream).

```bash
# 해시 비중 (spike A)
go run ./tools/hashshare -model t4_tiered_haircut_margin_3pool -tier 50 -users 8 -capacity 50 -out /tmp/p.pprof
go tool pprof -top -focus='VerifyMerkleProof|UpdateMerkleProof' -nodecount=80 /tmp/p.pprof   # Merkle 누적
go tool pprof -top -focus='poseidon' -nodecount=80 /tmp/p.pprof                              # 전체 Poseidon

# 비교자 비용 (spike C)
go run ./tools/cmpcost -op leq64 -n 1500     # 현재 comparator
go run ./tools/cmpcost -op subrc64 -n 1500   # rangecheck 재정식화
go -C /tmp/upcmp run . -op leq64 -n 1500     # upstream v0.15

# 비교 share
go tool pprof -top -focus='AssertIsLessOrEqualNOp|CmpNOp' -nodecount=300 /tmp/p.pprof
```

측정 상세는 메모리 `m0-spike-a-hash-share` / `m0-spike-b-bn254-poseidon2-gkr` /
`m0-spike-c-comparator-cost`.
