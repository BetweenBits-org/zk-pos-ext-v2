# M2-revision — Poseidon2 arity-adaptive hashing (B-full)

**시점**: 2026-06-23 · **게이트**: `PRODUCTION_ROADMAP.md §3` G21 (M2 재방문) · **브랜치**: `v2/m2r-poseidon2-arity` (M4 tip 위)
**선행**: M2(`docs/M2_POSEIDON2.md`, Poseidon2 도입), M3(비교 재정식화), M5(리허설), M6(audit readiness), M4(GPU)
**근거**: Poseidon2 ePrint 2023/323, SAFE ePrint 2023/522, 회귀 메모리 `m2-poseidon2-rate1-regression.md`

## 0. 문제 (M2 회귀) — 코드로 확정

M2 는 엔진의 모든 해시를 gnark 기본 **Poseidon2 width-2 Merkle-Damgård** 로 깔았다.
`hash/merkle-damgard.go` 의 `Write` 가 입력을 32B 블록으로 쪼개 **블록당 `Compress`
1회 = permutation 1회** 를 수행한다. 즉:

> **n-입력 해시 = n permutation** (rate-1).

host(`gnark-crypto/hash/merkle-damgard.go`) 와 circuit(`gnark/std/hash/poseidon2.New`)
가 같은 구조이므로 회귀가 양쪽에 대칭으로 존재한다. 원조 Poseidon 은 arity 에 맞춘
**단일 wide permutation** 이었고, 이 때문에 M2 가 M3 재정식화(−59.7%) 이득을 거의
상쇄했다(측정: t4 cap50/u8 516k→987k, +91%; production 64M-shape 순 −25%).

부수 결함: 이 MD 구성은 upstream 주석이 명시하듯 **명시적 패딩이 없어** generic data
에 대해 collision-resistant 가 아니다(`H(x) == H(x‖0…)`). 가변길이 commitment 에서는
soundness 표면이다. 아래 SAFE sponge 가 길이를 capacity 에 바인딩해 이 문제도 닫는다.

## 1. 결정 = B-full (사용자 확정)

upstream Poseidon2 permutation 을 **그대로 재사용**(재구현 금지)하고, **모드만 arity
적응형**으로 바꾼다. permutation/파라미터는 손대지 않으므로 host==circuit 일치가
upstream 에서 보장된다(§2). 손으로 짜는 구성은 sponge **한 가지** 뿐이다.

확정된 설계 선택 (사용자 승인 2026-06-23):

1. **2-모드 구성** — (A) Merkle 2-to-1 = upstream `Compress`; (B) 그 외 전부 = **단일
   width-16 SAFE sponge**. (원안의 leaf 전용 width-8 은 폐기 — 절감 <1%, audit 표면만 증가.)
2. **sponge capacity c=2, rate r=14** (width 16). 128-bit 보안 정석(2·128/⌊log2 p⌋≈2 elem).
3. **검증 = 3중** — (i) permutation 외부 KAT(Horizen/논문) + (ii) SAFE 스펙 trace 벡터 +
   (iii) host==circuit 동치. 단일 host==circuit 일치만으론 "표준 부합" 미증명(M2 의 약점)이라
   외부 앵커(i)와 스펙 trace(ii)를 더한다.

## 2. upstream 이 제공하는 primitive (코드로 확정)

| 항목 | host (gnark-crypto v0.20.1) | circuit (gnark v0.15.0) |
|---|---|---|
| 지원 width | `{2,3}` + `{4,8,12,16}` | 동일 (`NewPoseidon2FromParameters`) |
| width-16 라운드 | rF=8, rP=57, d=5 (hardcoded 상수표) | 동일 |
| 라운드키 출처 | `poseidonbn254.NewParameters(16,8,57)` | **같은** `poseidonbn254.NewParameters` 에서 파생 |
| bare permutation | `(*Permutation).Permutation([]fr.Element)` | `(*Permutation).Permutation([]frontend.Variable)` |
| 2-to-1 compress | `(*Permutation).Compress(l,r []byte)` = `perm([l,r])[1]+r` | `(*Permutation).Compress(l,r)` = `api.Add(perm([l,r])[1], r)` |
| field sponge | **없음** | **없음** |

**핵심**: 임의 width w∈{4,8,12,16} 에서 host·circuit 라운드키가 동일 코드(`poseidonbn254.NewParameters`)
에서 나오므로, 그 위에 **동일한 모드(흡수/짜냄/패딩/capacity)** 를 양쪽에 구현하면
host==circuit 가 구성적으로 보장된다. `Compress` 는 양쪽 내장이며 공식이 동일하다.

## 3. 엔진 해시 arity 지도 (t4 production 기준)

| 논리 해시 | 위치 | 회수 | arity | 새 모드 |
|---|---|---|---|---|
| Merkle 2-to-1 (verify+update) | `core/circuit/merkle.go`, host `core/tree`·`core/host/merkle.go` | **56 / user** | 2 | **A: Compress** |
| account leaf | `core/host/account.go`, circuit `accountHash` (4모델), `core/tree.EmptyAccountLeafHash` | 1 / user | 5 | B: sponge |
| BatchCommitment | `core/circuit/commitment.go:BatchCommitment`, host witness_runner | 1 / batch | 4 | B: sponge |
| CEX commitment (before+after) | circuit `actualCexAssetsCommitment`/`…After…`, host commitment.go | 2 / batch | #assets×20 (대형) | B: sponge |
| userAssetsCommitment | `core/circuit/commitment.go:ComputeFlatUint64Commitment` | 1 / user | ≈2×assets | B: sponge |
| randomChallenge | circuit `randomChallenge` | 1 / batch | #users+1 | B: sponge |
| userAssetIdHashes[i] | circuit | 1 / user | ⌈assets/15⌉ | B: sponge |
| sumtree node/leaf (비-zk, G19) | `core/sumtree` | 측면라인 | 4 / 1 | B: sponge (host 자기일관) |
| PolicyCommitment (비-zk, 거버넌스) | `core/tierpolicy` | 측면라인 | 가변 | B: sponge (streaming) |

비용 레버: ① Merkle(56/user, 절대 최대) ② 가변 commitment(CEX 대형 + userAssets). leaf/
batchCommitment(고정 소형)은 미미하나 sponge 1회로 흡수.

## 4. 모드 A — Merkle 2-to-1 (`Compress`)

`poseidon.Compress(l, r)` 신설 (host + circuit), 내부는 upstream width-2 `Compress`:

```
Compress(l, r) = Poseidon2_perm_w2([l, r])[1] + r        (feed-forward, 1 permutation)
```

- circuit `core/circuit/merkle.go`: `Poseidon(api, d1, d2)` → `poseidon.Compress(api, d1, d2)`.
- host SMT `core/tree`: zkbnb-smt `NewHasherPool` 가 받는 `hash.Hash` 를 **정확히 2블록을
  버퍼해 Sum 에서 Compress** 하는 wrapper(`compressHasher`)로 교체. (현행 streaming
  digest 는 2블록 sponge 가 되어 Compress 와 불일치 → Merkle 경로는 절대 streaming 으로
  보내지 않는다.)
- host verifier `core/host/merkle.go`: `NewPoseidon()` 누적 → `poseidon.Compress(left,right)` 직접.

> **⚠ 리스크(slice ② 확인 항목)**: bnb-chain/zkbnb-smt 내부 노드 해싱이 순수 2-to-1
> (left‖right, prefix/도메인 바이트 없음)인지 코드로 확인한다. 추가 바이트가 있으면
> Compress 와 불일치 → 그 경우 SMT 해셔를 sponge(2) 로 두고 circuit 도 sponge(2) 로
> 맞추는 fallback(이득은 leaf·commitment 만, Merkle 은 현행 유지). 확인 후 확정.

회수: 각 2-to-1 이 2 perm → 1 perm, **≈2×** (per-user 최대 절대 레버).

## 5. 모드 B — width-16 SAFE sponge (단일 손-구현 구성)

### 5.1 파라미터
- permutation: Poseidon2/BN254, **t=16, rF=8, rP=57, d=5** (upstream 상수표; host·circuit 동일).
- sponge: **capacity c=2, rate r=14**.
- 상태 `S=[s_0..s_15]`. **rate lanes = S[0..13], capacity lanes = S[14..15]**. squeeze 는 `S[0]`.

### 5.2 capacity 초기화 = tag (compile-time 상수)
gnark 에서 `Poseidon(api, in...)` 의 `len(in)=L` 은 circuit 구성 시점에 Go `int` 로 확정된다
(Variable 아님). 모든 call-site 의 L 은 batch shape 로 고정 → **tag 는 컴파일타임 상수**.
host·circuit 가 **동일한 순수-Go 함수 `DeriveTag(L)`** 를 호출해 capacity 2 lane 을 채운다
(circuit 은 그 값을 상수로 emit). in-circuit tag 계산 없음.

SAFE(2023/522) 원칙 = capacity 에 IO-pattern + domain + 파라미터셋을 **단사(injective)
인코딩**해 도메인 분리·길이 바인딩을 달성(패딩 비트 불요). 본 엔진은 외부 interop 가 없으므로
(주권 해시) SAFE 의 *보안 설계* 를 따르되 tag 는 단사 필드 인코딩으로 고정한다:

```
absorb_word  = 0x8000_0000 | uint32(L)         # L < 2^31 (assert)
squeeze_word = 0x0000_0001                      # squeeze 1 element
DOMAIN       = <고정 u32 엔진 상수>             # 단일 전역 도메인 (API 무변경)
tag[0] = fe( absorb_word + squeeze_word·2^32 + DOMAIN·2^64 )
tag[1] = fe( t + rF·2^16 + rP·2^32 + c·2^48 + r·2^56 )   # 파라미터셋 바인딩
S = [0,0,…,0(14개), tag[0], tag[1]]
```

서로 다른 (L, 파라미터셋, 도메인) 은 서로 다른 IV → IO-pattern 분리. 단일 전역 DOMAIN
이므로 **공개 API `Poseidon(api, x...)` 는 75 call-site 무변경**(M2 전략 유지). per-family
도메인은 방어심화 옵션이나 각 digest 가 특정 바인딩값과 대조되므로 soundness 상 불요.

### 5.3 absorb / squeeze
```
pos = 0
for x in input:               # L elements
    S[pos] = S[pos] + x       # field add (capacity lane 미접촉: pos∈[0,r))
    pos += 1
    if pos == r: Permutation(S); pos = 0
if pos > 0: Permutation(S)     # L 이 r 의 배수면 직전 chunk 에서 이미 perm → 중복 금지
return S[0]                     # squeeze 1
```
- L≥1 (현행과 동일, L=0 은 panic).
- 첫 perm 이 tag(capacity)와 첫 chunk 를 섞어 IO-pattern 을 출력에 바인딩.
- perm 수 = ⌈L/14⌉. 예: leaf(5)=1, batchCommitment(4)=1, userAssets(~100)=8, CEX(수천)=⌈·/14⌉.

### 5.4 공개 API 매핑 (M2 와 동일 — 내부만 교체)
| 패키지 | API (유지) | 내부 (M2 MD → M2R) |
|---|---|---|
| `core/poseidon` (host) | `Poseidon(...*fr.Element)`, `PoseidonBytes(...[]byte)`, `NewPoseidon() hash.Hash`, `BlockSize` | width-16 SAFE sponge; `NewPoseidon` 의 streaming digest = 버퍼-후-sponge |
| `core/poseidon` (host) | **`Compress(l,r *fr.Element) *fr.Element`** (신설) | upstream width-2 Compress |
| `core/circuit/poseidon` | `Poseidon(api, ...Variable)` | width-16 SAFE sponge |
| `core/circuit/poseidon` | **`Compress(api, l, r) Variable`** (신설) | upstream width-2 Compress |

tag/파라미터 공유 = 순수 패키지 `core/poseidon/safeparams`(gnark frontend 무의존, big.Int/uint).
host·circuit 양쪽이 import.

## 6. 검증 (3중) — 구현됨

1. **permutation cross-impl KAT** — 3중 앵커:
   - (in-repo) width-16 permutation 을 host gnark-crypto ↔ circuit gnark 두 독립 구현이
     동일 출력 + frozen 회귀벡터(`TestWidth16PermutationKAT`). Compress(width-2)도
     host==circuit(`TestEngineCompressHostMatchesCircuit`) + frozen KAT(`TestCompressKAT`).
   - (paper) permutation 미수정 upstream; MDS 행렬은 upstream `TestExternalMatrix` 가
     ePrint 2023/323 와 대조.
   - **(절대-외부) HorizenLabs Rust 레퍼런스 cross-check 완료(2026-06-23)** — gnark 의
     실제 상수를 Horizen 의 **독립 Rust permutation** 에 주입해 gnark-Go 출력과 대조:
     **t=2(Compress)·t=3·t=16(sponge) 전 lane 일치**. 재현 절차/스크립트 = `tools/poseidon2xcheck/`.
   > **provenance 발견(중요)**: Horizen BN256 레퍼런스는 **t=3 만** 정의(우리 width 2·16 없음);
   > 게다가 gnark 은 라운드상수를 **자체 생성**(t=2,3=seed→Keccak; t≥4=audited 상수표)해
   > Horizen 의 published 상수와 **t=3 에서도 다름**(gnark `2ba117ae…` ≠ Horizen `1d066a25…`).
   > → "Horizen 벡터와 직접 일치"는 원천 불가. 의미 있는 검증 = **동일 상수 → 동일 알고리즘
   > 출력**(위 cross-check, PASS). 즉 *permutation 알고리즘* 은 독립 Rust 레퍼런스로 앵커되고,
   > *상수* 는 gnark-crypto 의 결정적·audited 파라미터(재현 가능)다.
2. **SAFE 스펙 trace 벡터** (`TestSpongeMatchesSAFETrace`) — §5 구성을 prose 기준으로 **독립
   재구현**한 trace 가 production sponge 와 arity {1,4,5,13,14,15,16,28,29,50} 에서 일치.
   tag 단사성(`TestDeriveTagInjective`).
3. **host==circuit** (`TestEnginePoseidonArities`) — sponge 를 arity {1,2,3,4,5,13,14,15,16,
   28,29,100}(rate-14 chunk 경계 포함) 에서 host==circuit 동치. engine 해시정체성 KAT
   freeze(host `TestHostPoseidonKAT` + circuit `TestCircuitPoseidonMatchesHostKAT`).

## 7. 하드코딩 해시상수 갱신 (= 해시정체성 재변경 = ceremony 체크리스트)

해시정체성이 또 바뀐다(leaf=sponge, Merkle=Compress, root=Compress 체인). 갱신 대상
(M2 §3.1 의 전수표 그대로, 값만 재계산):

| 상수 | 위치 | 새 값 (M2R) | 검출 |
|---|---|---|---|
| `EmptyAccountLeafNodeHash` (×4) | `core/solvency/*/circuit/constants.go` | `1bb3780c…edcca` (= sponge(0,0,0,0,0)) | t1 full e2e prove ✅ |
| `emptyAccountTreeRootHex` | `pkg/verifier/verifier.go` | `146f0d04…b84f` (empty depth-28 root, Compress 체인) | **M5 full smoke** (verifier chain check) |
| host `EmptyAccountLeafHash`, sumtree `emptyLeafHash` | `core/tree`, `core/sumtree` | 런타임 계산(자동) | — |
| KAT freeze (host+circuit Poseidon, Compress, width-16 perm) | `core/poseidon/*`, `core/circuit/*` | 재freeze ✅ | test |

> 교훈(M2): 상수 audit 은 `core/` 뿐 아니라 `pkg/verifier` 까지, in-memory e2e 가 아니라
> **full-service smoke** 만 verifier chain check 를 실행한다 → slice ⑤ 필수.

## 8. 슬라이스
| # | 슬라이스 | 검증 | 상태 |
|---|---|---|---|
| ① | 본 스펙 문서 | — | ✅ |
| ② | 모드 A: `Compress` (host+circuit) + merkle/tree/verifier 재배선 + perm KAT | build/vet/test-short; host==circuit; zkbnb-smt 2-to-1 확인 | ✅ |
| ③ | 모드 B: width-16 SAFE sponge (host+circuit) + `Poseidon` 내부 교체 + safeparams + 3중 KAT | build/vet/test-short; 3중 검증 | ✅ |
| ④ | 상수 갱신(§7) + M6 tamper 재green + t4 회수 실측(tools/hashshare) + 외삽 | tamper green; t1 e2e prove green; 회수 측정 | ✅ |
| ⑤ | M5 리허설 재실행(4모델 re-setup + smoke.sh) + manifest 갱신 + 문서/handoff/memory | full smoke green | 진행 |

### 8.1 회수 실측 (slice ④, 2026-06-23, tools/hashshare, t4 tier50/cap50)

| 지표 | M3-원조(single-perm) | M2(rate-1 MD) | **M2R(B-full)** | vs M2 | vs 원조 |
|---|---|---|---|---|---|
| 총제약 @u8 | 516,411 | 986,919 | **492,411** | **−50.1%** | **−4.6%** |
| 총제약 @u16 | — | — | 740,484 | — | — |
| per-user slope | 32.7k | 61.6k | **31,009** | **−49.7%** | **−5.2%** |

- 회귀 **완전 회수 + 원조 미세 하회**. Poseidon 이 profile Top 에서 사라짐(multicommit 56%·
  rangecheck 30%·lookup 14% 가 지배) → 해싱은 더는 레버 아님.
- **production 64M-shape**(cap500/tier50/users700) 함의: 회귀가 더한 per-user 초과
  (61.6k−32.7k=28.9k)×700 ≈ **20.2M 초과 제거** → 회귀의 ~48.1M(A100-80GB급)에서
  ~25M대(reformulation-alone −59.7% 수준, L40S급)로 복귀. COGS north-star 회복.
  (선형 projection; per-user slope 는 capacity 무관, 측정된 31,009 기준.)
- **상수 검증**: t1 full e2e prove(`TestT1ProverEndToEnd`) green = `EmptyAccountLeafNodeHash`
  실증; M6 tamper(`TestT1FullBatchTamperRejection`) green. `emptyAccountTreeRootHex` 는
  M5 full smoke(verifier chain check)가 검증 = slice ⑤.

## 9. 타이밍
프로덕션 MPC ceremony 미실행(M5=리허설) → 지금 해시 변경 추가비용 0. 본 변경 후 M5
리허설만 재실행하면 정체성 재고정 완료.

## 9.1 회로 정체성 manifest (M2-revision, cap5/5_10, M5 §3 supersede)

해시·Merkle 모드 변경 → 4모델 `.r1cs` SHA-256(결정적 회로 앵커) 전부 변경. M5 값 대체:

| 모델 | M2-revision `.r1cs` SHA-256 | (M5 구값) |
|---|---|---|
| t1_simple_margin | `218b11bb765de8ad4e2597eaa1820d9ef6fe544e889d65a0eec840c2c785b866` | (891887d2…) |
| t2_static_haircut_margin | `e4ca90c854c5c42bbfc3c097a601797d51d5f53e3d4ae4eb849e1ff8b7504bbc` | (c90a4722…) |
| t3_tiered_haircut_margin_1pool | `c9062837adadb43b6d56aceaa876f3d7a749caf98184d6d7f0cd275a9b949191` | (3adee615…) |
| t4_tiered_haircut_margin_3pool | `85cda088dd4be7360af556b634b9b74b88ea1fa61fdeb98d5351302745e803fc` | (M2R 구값 `0653318e…`; M8 재기준화 ↓) |

- r1cs 크기도 축소(예: t1 25.4MB→16.97MB) = 회수의 부수 실증. vk 는 비결정(MPC trust-root).
- **M8 재기준화 (2026-06-24)**: t4 `0653318e…`→`85cda088…`. 회로의 디버그 `api.Println` 2줄
  제거 — **제약 0개 변화**(cons/pub/sec/int 불변), gnark `LogEntry`(소스 `file:line` + 포맷
  문자열)만 r1cs에서 사라짐. t4가 박던 유일한 소스-라인 의존이 제거되어 **이후 t4도 t1/t2/t3
  처럼 소스 포맷에 무감각**(라인 시프트 → 해시 불변, 실측). t1/t2/t3는 본래 Println 없어 불변.
  사유·검증 = `docs/M8_ALPHA_EXTENSIBILITY.md`.

## 10. 진행 로그
- 2026-06-23 — slice ① 스펙 확정. 2-모드(Compress + 단일 width-16 SAFE sponge c=2/r=14),
  tag=컴파일타임 단사 인코딩, 3중 검증, API 무변경. 브랜치 `v2/m2r-poseidon2-arity`.
- 2026-06-23 — slice ②~⑤ 완료. **B-full landed**.
  - ② Merkle Compress (host+circuit), zkbnb-smt 2-to-1 순수 확인. ③ width-16 SAFE sponge +
    safeparams, 3중 검증 green. ④ 상수 갱신 + 회수 실측(cap50/u8 986,919→**492,411**,
    −50.1%, 원조 −4.6%; per-user 61.6k→**31.0k**). ⑤ **4모델 full smoke green**(새 스택,
    verifier chain check "All proofs verify passed" + user "verify pass") + r1cs manifest(§9.1).
  - 잔여 = **프로덕션 MPC ceremony**(M5 §5 와 동일, 거버넌스/인프라). 본 변경으로 묶이는
    재-ceremony 비용 0(리허설만 재실행). 외부 audit 가 sponge/Compress 모드를 SAFE/Poseidon2
    레퍼런스와 함께 검토 + Horizen Rust perm 절대-외부 cross-check 권고(§6).
