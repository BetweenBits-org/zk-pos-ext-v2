# Production Roadmap — zkpor Engine (go-forward)

이 문서는 **go-forward 로드맵**이다 (재편 2026-06-22). 1차 로드맵의 stage·gate
**이력**(Stage R0~MS, closed gates G1·G2·G4~G13·G17~G19 등)은
`PRODUCTION_ROADMAP_v1_FROZEN.md` 로 **migration**되었고 그 문서는 frozen이다.
본 문서는 그 위에서 **두 트랙(v1 freeze / v2 sovereign fork)** 으로 재편한
현재 계획만 담는다.

## Source-of-truth Priority

문서가 충돌하면 아래 우선순위로 해소한다.

| 우선순위 | 문서 | 역할 |
|---:|---|---|
| 1 | `core/spec/*` 코드 | frozen 계약 (인터페이스·카탈로그 상수·명명 규약). 코드가 source. |
| 2 | `docs/01-project-context.md` | 컨셉·scope·strong guarantee·preserve 결정. |
| 3 | `docs/02-module-architecture.md` | ConstraintModule + Profile architecture lock. |
| 4 | **`PRODUCTION_ROADMAP.md` (이 문서)** | **go-forward** stage·gate·deferred work 의 source-of-truth. |
| 4b | `PRODUCTION_ROADMAP_v1_FROZEN.md` | 1차 로드맵 **이력**(frozen). closed gate 의 결정 트레일은 여기. |
| 5 | `AGENTS.md`, `CLAUDE.md` | agent contract / 자동 로드 메모리. |
| 6 | `HANDOFF.md` | 현재 시점 인수인계 (휘발성). |
| 7 | `docs/06-units-and-scaling.md` 등 docs | 단위·방법론 reference. |

## 0. 재편 배경 — 1차 로드맵 완료

frozen 문서가 기록하는 1차 로드맵이 확보한 것:

- **제품 정체성** — 4-tier 솔밴시 카탈로그(T1~T4) ⟂ profile 직교, R7 freeze.
- **대형 플랫폼 audit 차용** — Binance OSS zk-PoR v2 lineage. *독자 audit 비용의 의도적 연기*.
- **SaaS 이식성** — port inversion(R12-E/F/G), 자립 Go 모듈(`zk-pos-ext`), declarative profile.
- **동작 검증** — 4모델 E2E smoke, 1M-scale 측정(R11-D), GPU 검증(R13, L4 2.65×).

→ **"빌린 신뢰 위에서, 이식 가능하고, 실제 동작하는 도구"** 완성. 이것이 곧 **v1**이다.

## 1. 두 트랙 프레임

```
v1 (frozen) ── 빌린 신뢰로 지금 판다 ───────────────┐  현 repo (zk-pos-ext)
   · 아키텍처/기능 freeze. 유지보수 + first-customer pull 만.   │  borrowed Binance audit
   · 영업·onboarding(BAU).                                      │
                                                                │
v2 (sovereign) ── 최종 목표로 공격적 R&D (병렬, 지금 시작) ──┘  분리 fork
   · 독자 audit + upstream gnark + 독자 Poseidon2 + GKR + GPU.
   · 출시 전에도 영업 자산. cutover 만 트리거-게이트.
```

| | v1 | v2 |
|---|---|---|
| 정체 | frozen 제품 | sovereign 엔진 |
| 신뢰(거래소 audit) | **빌린**(Binance lineage) | **독자** |
| repo | 현 `zk-pos-ext` | **fork = 분리노선** |
| 스택 | 현 bnb-chain gnark fork (v0.10) | upstream gnark v0.15 + 독자 Poseidon2 |
| 비용/시점 | 낮음 / 지금 판다 | 높음 / 지금 R&D·트리거 시 cutover |

**프레임의 핵심**: freeze가 "주권 vs GTM 속도" 긴장을 해소한다. v1이 팔리는 동안
v2가 연구된다 — 충돌 없음. v2의 **R&D는 지금**(리드타임 + 영업자산), **cutover만
트리거-게이트**.

## 2. Track 1 — v1 Freeze & Sell

### 상태
**1차 영업 준비 완료.** 4모델 회로 + reference/declarative profile + 5 서비스
4-model dispatch + standard CSV + 자립 모듈 + 측정 baseline. (상세 = frozen 문서.)

### Freeze 정책
- 아키텍처/기능 **freeze**. v1에 신규 feature·신규 model·신규 module 안 올린다.
- 허용: 유지보수 fix + **first-customer pull-based closer**(아래)만.
- **원칙: 고객(deal)이 당기지 않는 readiness는 만들지 않는다.** (T4 과투자 역전 차단.)

### v1 closers (pull-based, "A0")
| closer | 상태 | trigger |
|---|---|---|
| **G20 operator policy pin (B-wire)** | B-core landed (`core/tierpolicy` + `SnapshotSource.PolicyCommitment` + `VerifyCommitment`). **잔여**: (a) `profile.toml [risk_policy] commitment` additive 필드, (b) snapshot-load digest 대조 reject(fail-closed). | 첫 operator-enforced 정책 고객 |
| **예금자-검증 신뢰** (self-inclusion verifier, G14) | 제품 표면. zk가 보장 못 하는 *누락 공격* 보완책(`docs/01`). | 첫 customer SLA 협상 |

### 이번 재편 결정 — v1에서 제거/이관 (2026-06-22)
| 항목 | 처리 | 근거 / 결과 |
|---|---|---|
| **T2 trusted setup 재실행** | **소멸 (ELIMINATED, 연기 아님)** | v1 GTM(SEA-spot)에 T2 고객 없음 + v2가 전 모델 재-ceremony → v1 재실행은 낭비. 회로의 `haircut_bp≤10000` cap(soundness)은 **유지**. **결과: T2 production key가 capped 회로와 미정합 → v1에서 T2는 dormant**(재-ceremony 시점 = v2). |
| **GPU 영구 통합 (gpu wire)** | **→ v2** | build-tag seam(`core/host/prove_*.go`)은 이미 v1 코드에 dormant(CPU 빌드 no-op)로 유지. 영구 통합(fork vendor/icicle v3)은 v2 재플랫폼과 묶임. |
| **gnark 보안권고 remediation** | **→ v2** | upstream v0.11이 픽스한 GHSA 2건 미적용. 보안 부채 해소 = upstream 이전 = v2 재플랫폼과 불가분(§3 참조). |

### Scope Boundary
v1 출하 단위 = **backend + CLI + file artifacts**. UI/web/사용자-facing 페이지는
engine 밖. (상세 = frozen 문서 §Scope Boundary. v1에서 불변.)

## 3. Track 2 — v2 Sovereign Engine (분리 fork)

### Repo 모델
`zk-pos-ext`를 **fork → 분리노선**으로 진행한다. v1(현 repo) frozen, v2(fork)에서
공격적 병렬 R&D. v1 오염 0 + 1회 재플랫폼으로 모든 변경을 묶는다.

### North star (definition of done)
> **독자 audit** + **upstream gnark v0.15** + **독자 Poseidon2 stack(host+circuit)** +
> **회로 산술 최적화(비교 재정식화)** + **GPU 영구 통합** = **최저 prove-COGS의 독자 신뢰 PoR 엔진.**

*M0 de-risk(2026-06-22) 반영*: 기존 "Poseidon2-GKR 회로 최적화"는 측정상 미정당
(상한 ≤15% + in-circuit GKR 검증 고정비 1~10M 가 상쇄) → **비교 재정식화**(≤ →
rangecheck(차이), ~46-57% 제약 감축 실측)로 교체. 근거 `docs/M0_DERISK_REPORT.md`.

### 왜 fork / 왜 분해 불가 (구조적 필연)
upstream gnark/gnark-crypto에는 **원조 Poseidon이 없다**(Poseidon2만; gnark v0.15
`std/hash` = mimc·poseidon2, gnark-crypto v0.20 `fr` = poseidon2). zkpor의 account
leaf·SMT 노드·batch commitment는 전부 원조 Poseidon. → **stale fork를 벗어나는
순간 = 해시 정체성 변경 = 재-ceremony = 재-audit.** "보안만 bump"하는 값싼 경로가
존재하지 않는다. 따라서 보안·독자성·최적화는 **한 motion**이고, 분리 fork에서
1회 재플랫폼으로 처리하는 것이 맞다.

### Milestone 0 — de-risk spikes ✅ 완료 (2026-06-22)
- **(a) T4 해시 비중** — 해싱 비지배적: Merkle(GKR 타깃) ~14.7%(50_700)/~2%(500_92), 산술 ~67% 지배.
- **(b) BN254 Poseidon2-GKR readiness** — BN254 Poseidon2 = upstream v0.15 ready(M2 OK); 그러나 GKR-in-Groth16 고정비 1~10M + small-field 타깃 → **M3 미정당**.
- **(c) 추가 — 비교자 비용** — 라이브러리 교체 ~3%(무의미), **비교 재정식화 ~46-57% 실측**(패턴 soundness 실증).

**판정**: GKR(M3) 보류, M2 유지, **비교 재정식화를 신규 COGS 레버로 채택**. 상세 `docs/M0_DERISK_REPORT.md`.

### Milestone chain
```
M0 de-risk ✅ 완료 (결과 위)
  → M1 upstream gnark v0.15 base 🟢 브랜치 landed (`v2/m1-upstream-gnark-v015`, `docs/M1_MIGRATION_PLAN.md`)
       — gnark v0.15.0 + gnark-crypto v0.20.1, fork replace 제거. 원조 Poseidon
         (host+circuit) vendor + KAT freeze(해시 정체성 보존; 변경은 M2). fork `*NOp`
         비교자 → sovereign `core/circuit/cmp.go`(충실 이식, COGS-중립). build/vet/
         test + 4모델 e2e green. **비교 재정식화(46-57%)는 M3로 분리**(D-M1-2).
  → M2 독자 Poseidon2 stack  🟢 브랜치 landed (`v2/m2-poseidon2-stack`, `docs/M2_POSEIDON2.md`)
       — host(gnark-crypto v0.20)+circuit(gnark v0.15) Poseidon2 MD, 공개 API 유지(75 call site
         무변경), host==circuit 실증(arity 1..15+KAT). 원조 Poseidon vendor 제거. **해시 정체성
         변경**(account-leaf/SMT/commitment→Poseidon2; `EmptyAccountLeafNodeHash` 4모델 갱신).
         4모델 e2e green. 해시 변경 = M5 재-ceremony.
  → M3 회로 산술 최적화: 비교 재정식화  🟢 브랜치 landed (`v2/m3-comparison-reformulation`, `docs/M3_REFORMULATION.md`)
       — ≤/strict</sentinel 3-way → rangecheck(차이), 공유 rangechecker. 27 사이트 재정식화, `Cmp` 제거.
         **t4 −59.7% 실측**(목표 57.3% 초과; per-user −57.5%). per-pattern soundness 테스트 +
         4모델 e2e green. P3 sentinel 동치 증명 = 문서 §2-P3. full-batch tamper = M6 audit.
       └ (구) Poseidon2-GKR PoC = de-risk 미통과로 보류 (parked; M4 후 또는 배치당 해시 10×↑ 시 재평가)
  → M5 ceremony 리허설  🟢 브랜치 landed (`v2/m5-ceremony-rehearsal`, `docs/M5_CEREMONY.md`)
       — 4모델 재-setup + full smoke roundtrip green(새 스택 M1+M2+M3). r1cs 회로정체성 manifest.
         vk 비결정(toxic-waste)→프로덕션 trust-root=MPC vk. 프로덕션 MPC ceremony(다자·EC2·공개 vk)=별도.
  → M6 독자 audit (readiness)  🟢 브랜치 landed (`v2/m6-audit` (M5 위), `docs/M6_AUDIT.md`)
       — audit scope manifest(회로/해시 정체성·public statement·in/out-of-scope) + soundness
         dossier(M2/M3 증거 통합) + full-batch tamper fixture(M3 §6 잔여 닫음): t1(P1 격리+경계/P2/
         commitment/root) + t3(P3 sentinel/haircut-≤). 재정식화 3패턴+2바인딩 적대적 reject 실증.
         외부 audit engagement + 프로덕션 MPC ceremony = 거버넌스(별도).
  → M4 GPU 영구 통합 (upstream icicle v3.2.2, gpu wire)  🟢 landed + EC2 검증 (`v2/m4-gpu-icicle`, M6 위, `docs/M4_GPU.md`)
       — deprecated WithIcicleAcceleration() → upstream v0.15 accelerated/icicle 별도 백엔드 재배선
         (NewProvingKey+Prove seam; pk 임베드→.pk 불변; R13 fork-벤더 미결정 소멸). EC2 L4 실측:
         -tags icicle 빌드+GPU prove+verify OK, **prover-phase(warm) 5.13×@7M = R13 5.18×@4.4M
         동일**(가속 보존), overall 3.41×, `-curve=all` 필요 발견.
  → M2R 독자 Poseidon2 arity-적응 (B-full, M2 rate-1 회귀 수정)  🟢 landed (`v2/m2r-poseidon2-arity`, M4 위, `docs/M2R_POSEIDON2_ARITY.md`)
       — M4 측정 중 발견한 회귀(M2 가 Poseidon2 를 width-2 rate-1 MD 로 깔아 입력당 perm 1회) 수정:
         (A) Merkle 2-to-1 = upstream `Compress`(1 perm); (B) leaf·commitment 등 = 단일 width-16
         SAFE sponge(c=2/r=14). permutation 미수정(upstream 재사용). t4 cap50/u8 986,919→**492,411**
         (−50.1%, 원조 516,411 대비 −4.6% 하회); per-user 61.6k→31.0k. 3중 검증 + 4모델 full smoke
         green + r1cs manifest 갱신. → G21 R&D 마일스톤 전부 landed.
  → M7 두-모드 trusted setup (MPC ceremony 도구)  🟢 landed (`v2/m7-ceremony-tooling`, M2R 위, `docs/M7_CEREMONY_TOOLING.md`)
       — setup 모드 2종: 단독(`pkg/keygen`) + MPC(`pkg/ceremony`, gnark mpcsetup Phase1+Phase2
         in-process 다자 리허설). 동일 산출물 + provenance sidecar(`core/setupmeta`, 3-mode,
         r1cs_sha=manifest 앵커). `cmd/ceremony`(keygen.NewCircuit 포트 주입). de-risk 게이트
         green. 프로덕션 MPC ceremony de-risk = 도구 측 준비; 분산 운영·공개 beacon·참여자
         구성은 거버넌스. own-Phase1 느림→PoT 재사용 다음 슬라이스.
  → M8 알파 확장성: 외부 모듈 SDK + 합성 배선  🟢 landed — S1~S5 전부, G22 closed (`v2/m8-alpha-extensibility`, `docs/M8_ALPHA_EXTENSIBILITY.md`)
       — 주권(G21·COGS)과 직교한 **확장성** 축. 운영자가 base 회로(t1~t4) 무수정으로
         customer/regulator 추가 제약(alpha)을 **외부 repo 에서 작성·합성·주입**. 슬라이스:
         ✅S1 last-mile 배선(`NewConstraintModule`→`SetConstraintModule`, 키스톤)·✅S2
         `ComposeModules`(Composite, sort+join ID = G16)·✅S3 SDK 표면 freeze(=G3)·✅S3b/S3c
         witness·verify 배선·✅**S4 외부 repo distribution**(레퍼런스 `examples/zkpor-alpha/`:
         universal 모듈 4모델 자가등록 + `cmd/zkpor-keygen` 한-줄 blank-import + seam_test;
         compile-delta +187 + full keygen.Run 산출물; **코어 0 변경**; `docs/02 §6.2` lock 갱신)·
         ✅**S5 ceremony 매트릭스**(`docs/M8_CEREMONY_MATRIX.md`: 키 정체성 4축 + 신뢰모드 매핑 +
         사전계산 거버넌스 프로세스 6단계). **동적 로딩(.so) 영구 거부**(lock 유지) — 확장은
         *모듈 거주지*(in-repo→외부-repo)뿐. **게이트 G22 closed**(G3·G16 하위 닫음). 실제 외부
         repo·원격 배포 + 분산 production MPC 실행 = 별도 거버넌스(모듈경로/`GOPRIVATE` 선결, G21 공유).
  → M9 2-기둥 PoR: PoA(자산측) 기둥  📐 S0 게이트 비준 (설계 doc-first, 코드 미착수) (`docs/M9_POA_PILLAR.md`)
       — 주권(G21)·확장성(G22)과 직교한 **정체성 확장** 축. PoS+PoA=PoR 에서 엔진은
         부채측(PoL)만 — 스테이블코인 발행(per-holder=No)은 발행량이 단일 신뢰가능 숫자라
         체인이 PoS 를 대신 내주고 엔진 슬롯이 빔 → 실제 작업은 자산측 **PoA(준비금 ≥ 발행)**.
         핵심: `core/circuit`(merkle·commitment·batch-commit·cmp·poseidon)이 *이미* 의미-중립
         커널(4모델+`core/alpha` 공유) → "추출"이 아니라 **공식화 + 2nd 소비자 `core/reserves`**.
         c4 는 claim(`발표==Σ`, 양 기둥)/mechanism(RLC scatter-add, PoL만) 두 겹 → PoA 는 포지션
         소수·dense 라 RLC 불필요(직접합)+평가(haircut)+커버리지(≥issuance, public input).
         cadence(30s epoch vs 24h 배치)=Profile 사안(커널 단일). 트리거 = iMKRW reserve-PoR 데모.
         **PoL 4모델 r1cs byte-identical 불변**(차용 audit lock). 단계 S0~S5(§8). 코드 미착수.
```

### v0.15 이전 = 필연 (COGS 무관) + 번들링
upstream v0.15 이전은 **① 보안권고 remediation(stale bnb fork = 미패치 GHSA)
② GPU path(icicle v3 = upstream 전제) ③ 주권(독자 Poseidon2)** 때문에 **COGS 와
무관하게 강제**된다. Poseidon2 자체는 **R1CS COGS ~중립**(실측 372 vs 원조 242 —
sbox 가 R1CS 지배). → M1·M2·M5(재-ceremony)는 어차피 1회 수행되며, **M3(비교
재정식화)를 동일 ceremony 에 흡수**해 별도 비용 0 으로 ~50% COGS 를 얻는다.
상세 `docs/M0_DERISK_REPORT.md §5.1`.

### 가드레일
1. **de-risk-first** — ✅ 작동함: M0 측정이 GKR ROI를 부정 → M3 보류, 비교 재정식화로 전환. 신규 최적화도 동일하게 측정-선행.
2. **capacity-cap** — v2가 v1 first-customer 지원(B-wire/onboarding)을 굶기지 않도록 % 상한.
3. **마일스톤 규율** — 분기 단위 검증 게이트. 출시 deadline 없는 research 표류 방지.

### Cutover 트리거 (v2 → production / 고객 migration)
`min(보안부채 강제, prove-COGS가 deal 차단)`. "고객이 독자성 요구"는 약한 보조
트리거. **R&D는 트리거 무관 = 지금 시작**; cutover(재-ceremony·마이그레이션·v1 EOL)만
트리거-게이트.

### 영업 자산
v2 로드맵 자체가 **출시 전 세일즈 차별화** — "독자 audit 엔진 + 최저 proving 비용으로
가는 길"이 *"Binance fork 아니냐"* 반론을 선제 차단한다.

## 4. Decision Log — 2026-06-22 재편

| # | 결정 | 비고 |
|---|---|---|
| D1 | **v1 freeze** (아키텍처/기능), 빌린 신뢰로 영업 지속 | 1차 영업 준비 완료 기반 |
| D2 | **v2 = `zk-pos-ext` fork, 분리노선** 공격적 병렬 R&D | freeze가 긴장 해소 |
| D3 | **T2 trusted setup 재실행 = 소멸** (연기 아님) | v2 재-ceremony가 흡수; T2 v1 dormant |
| D4 | **GPU 영구 통합 → v2** | seam은 v1 dormant 유지 |
| D5 | **gnark 보안권고 remediation → v2** | upstream 이전과 불가분 |
| D6 | **PRODUCTION_ROADMAP.md 전면 재작성**, 1차 이력 → frozen 문서 | 본 재편 |
| D7 | **M0 de-risk 완료 → M3(Poseidon2-GKR) 보류, 비교 재정식화 채택** (North star·M3 갱신) | spike A/B/C 측정; `docs/M0_DERISK_REPORT.md` |
| D8 | **M1 upstream 이전 = 브랜치 landed** (gnark v0.15.0/gnark-crypto v0.20.1; 원조 Poseidon vendor; `*NOp`→sovereign helper). **D-M1-2**: 비교 재정식화(46-57% COGS)는 M1에 흡수하지 않고 **supervised M3로 분리**(autonomous-run soundness 안전). | `docs/M1_MIGRATION_PLAN.md`; 커밋 `62fd1fa`/`ed33098`/`7bbc71c`+ |
| D9 | **M3 비교 재정식화 = 브랜치 landed** (M1 위). ≤/strict/sentinel 27 사이트 → rangecheck(차이), `Cmp` 제거. **t4 −59.7% 실측**(목표 57.3% 초과). soundness = per-pattern 단위테스트 + direction-검증 e2e; full-batch tamper = M6. | `docs/M3_REFORMULATION.md`; `v2/m3-comparison-reformulation` 4슬라이스 |
| D10 | **M2 Poseidon2 stack = 브랜치 landed** (M3 위). 원조 Poseidon(vendor) → upstream Poseidon2(host gnark-crypto v0.20 / circuit gnark v0.15), API 보존. **의도적 해시 정체성 변경**(→M5 재-ceremony). host==circuit 실증; `EmptyAccountLeafNodeHash` 4모델 갱신; 4모델 e2e green. | `docs/M2_POSEIDON2.md`; `v2/m2-poseidon2-stack` 3슬라이스 |
| D11 | **M5 ceremony 리허설 = 브랜치 landed** (M2 위). 4모델 재-setup + full smoke roundtrip(keygen→prove→verifier chain check→userproof) green, 새 스택. r1cs=결정적 회로정체성, vk=toxic-waste 비결정(→프로덕션 MPC). full smoke 가 2번째 해시상수(`pkg/verifier.emptyAccountTreeRootHex`, e2e 미검출) + 하네스 버그 검출·수정. **프로덕션 MPC ceremony 는 별도 거버넌스**. | `docs/M5_CEREMONY.md`; `v2/m5-ceremony-rehearsal` |
| D13 | **M4 GPU 통합 = 브랜치 landed + EC2 검증** (M6 위). M1 upstream 이전이 GPU 경로를 바꿈: deprecated `backend.WithIcicleAcceleration()`(v0.15 런타임 에러) → 별도 백엔드 `backend/accelerated/icicle/groth16`(독자 Prove + device-pointer pk). seam = `core/host/prove_{cpu,icicle}.go` 의 `NewProvingKey`+`Prove`(ProverOptions 제거); icicle pk 가 표준 pk 임베드 → `.pk`·trusted-setup 불변. **R13 fork-벤더 미결정은 upstream 네이티브 icicle 채택으로 소멸**. **EC2 L4(g6.4xlarge) 실측**: `-tags icicle` 빌드+링크 OK, GPU prove+verify OK, **prover-phase(warm) 5.13×@7M = R13 5.18×@4.4M 동일**(가속 보존; overall 3.41×, witness-solve 희석). **발견**: upstream dispatcher 가 4커브 import → `bootstrap-gpu.sh -curve=all` 필요(bn254-only 면 링크 실패). | `docs/M4_GPU.md`; `v2/m4-gpu-icicle` |
| D14 | **M2R Poseidon2 arity-적응 = 브랜치 landed** (M4 위). M2 rate-1 MD 회귀(입력당 perm 1회 → 해시 ~2배, M3 이득 상쇄) 수정 = **B-full**: (A) Merkle 2-to-1 = upstream `Compress`; (B) 그 외 = 단일 width-16 SAFE sponge(c=2/r=14, 컴파일타임 단사 tag). permutation 미수정(upstream 재사용); 공개 API 무변경. **회수**: t4 cap50/u8 986,919(M2)→**492,411**(−50.1%, 원조 −4.6% 하회); per-user 61.6k→31.0k. 3중 검증(perm cross-impl KAT + SAFE trace + host==circuit) + t1 e2e prove + M6 tamper + **4모델 full smoke** green. 해시상수 갱신(`EmptyAccountLeafNodeHash`×4, `emptyAccountTreeRootHex`), r1cs manifest 갱신(M5 supersede). 외부 audit: sponge/Compress 모드 = SAFE/Poseidon2 레퍼런스 + Horizen Rust perm cross-check 권고. | `docs/M2R_POSEIDON2_ARITY.md`; `v2/m2r-poseidon2-arity` 5슬라이스 |
| D12 | **M6 독자 audit(readiness) = 브랜치 landed** (M5 위). audit scope manifest + soundness dossier(M2/M3 증거 통합) + **full-batch tamper fixture**(M3 §6 잔여 닫음): t1(P1 격리+debt==equity 경계 accept/P2/commitment/root) + t3(P3 sentinel CollateralIndex 위조/haircut-≤). host `buildBatch` 정직 재계산 → 단일 tamper 격리. 재정식화 3패턴(P1·P2·P3)+2바인딩 적대적 reject 실증. **외부 audit 펌 engagement + 프로덕션 MPC ceremony = 거버넌스(별도)**; per-model t2/t4 fixture = 외부 audit 하네스(패턴은 공유 helper 등가 커버). M4(GPU)는 회로 불변 → audit 독립. | `docs/M6_AUDIT.md`; `v2/m6-audit` 3슬라이스 |
| D15 | **M8 알파 확장성 = 신규 마일스톤 채택** (2026-06-24, 설계 doc-first). 주권(G21)과 직교한 확장성 축. 외부 repo alpha 모듈(코어=버전고정 의존성, 빌드타깃=distribution repo) + `ComposeModules`(G16) + last-mile 배선(`NewConstraintModule`→`SetConstraintModule`; 현재 모듈 string 은 키 이름까지만 흐름) + SDK 표면 freeze(G3). **신규 게이트 G22** 가 G3·G16 을 하위로 닫음. §6.2 의 "engine PR+빌드" 가정을 **versioned 확장**(in-repo→외부-repo) — *동적 로딩(.so) 거부 lock 은 유지*. 사용자 결정: (1) 신규 마일스톤 (2) 설계 doc 우선 (3) 이번 턴 문서작업만. 코드 미착수, 브랜치 `v2/m8-alpha-extensibility` 미생성. | `docs/M8_ALPHA_EXTENSIBILITY.md` |
| D16 | **M8 S4 외부 repo distribution = landed** (2026-06-26, 브랜치 `v2/m8-alpha-extensibility`). G22 *메커니즘* closure. 신규 트리 `examples/zkpor-alpha/` = 외부 distribution repo 의 **in-repo 대역**: universal 알파 모듈(`acme.regulator_daily_cap_v1`, own public input=per-user debt cap + `UniversalBase` read, `init()` 가 4모델 `Specialize`+`RegisterConstraintModule` 자가등록) + `cmd/zkpor-keygen`(코어 `cmd/keygen` 복제 + **한-줄** blank-import) + `profile/regulator_cap.toml` + `seam_test.go`. **시밍 증명**: 4모델 registry + `NewConstraintModule` resolve + `keygen.NewCircuit` compile-delta(base 134958→135145, **+187 제약**) + full `keygen.Run` 산출물(module id 인코딩). **코어 파일 0 변경** → no-extension 4모델 정체성 보존(코어가 `examples/` 미import). `docs/02 §6.2` lock versioned 갱신(.so 거부 유지). **스코프 구분**: in-repo 레퍼런스 = 메커니즘 closure; **실제 외부 repo 생성·원격 배포는 별도 거버넌스**(S4 필수 아님) — 엔진 모듈경로가 v1 라인 `github.com/BetweenBits-org/zk-pos-ext` → v2(private `…-v2`) 버전핀에 rename/`replace`/publish 전략 + `GOPRIVATE` 선결. **잔여 = S5(ceremony 매트릭스 doc)**. | `docs/M8_ALPHA_EXTENSIBILITY.md §5/§9`; `examples/zkpor-alpha/README.md` |

| D17 | **M8 S5 ceremony 매트릭스 doc = landed → M8 완료, G22 closed** (2026-06-26, 브랜치 `v2/m8-alpha-extensibility`). 알파가 trusted-setup 키를 조합 폭발시키는 문제를 **거버넌스 매트릭스**로 lock: 키 정체성 4축(model × module-or-composite × asset_capacity × batch_shape) + 함정 둘(① capacity 가 `StandardKeyName` 에 미인코딩 → 다운스트림 동일 capacity 필수; ② composite=멤버집합이 정체성, sort+join 으로 인자순서 무관) · 네이밍/산출물(`<stem>.{pk,vk,r1cs,setup.json}`) · 매트릭스 폭발 경계(가능공간 `2^N` vs **단일소유·pull-약정 셀** = 실제 소수) · M7 신뢰모드 매핑(single/ceremony-rehearsal/ceremony, sidecar 3-mode 가 셀별 신뢰 기록) · 사전계산 거버넌스 *프로세스* 6단계(pull 트리거→셀 등록→리허설 게이트→composite invariant 검토→앵커 확인→on-demand fallback) · composite invariant 훅(G16). **doc 슬라이스**(코드 없음; M8 코드는 S1~S4 완결). **잔여=거버넌스 실행**: 실제 외부 repo·원격 배포 + 분산 production MPC ceremony 실행(G21 공유). | `docs/M8_CEREMONY_MATRIX.md`; `docs/M8_ALPHA_EXTENSIBILITY.md §6/§9` |

| D18 | **M9 2-기둥 PoR(PoA 자산측 기둥) = 신규 마일스톤 채택** (2026-06-30, 설계 doc-first, M8 채택 패턴). 주권(G21)·확장성(G22)과 직교한 **정체성 확장**: 단일 PoL 엔진 → 2-기둥(PoL+PoA, 커널 공유) 솔벤시 플랫폼. **동기**: PoS+PoA=PoR 에서 스테이블코인 발행(per-holder=No)은 발행량이 단일 신뢰가능 숫자(온체인 `totalSupply`/거버넌스)라 체인이 PoS 를 대신 제공 → 엔진 부채-기계(c1~c4 계정트리+합등식) 슬롯이 빔; 실제 작업 = 자산측 **PoA(준비금 ≥ 발행)**, 엔진 미수행 반쪽. **트리거** = iMKRW reserve-PoR 데모(`http://15.165.47.240:3100/`: 현금+국고채≤1y+RP, 105% 초과담보, 준비금 머클루트 30s 재계산, 2-of-3 MPC 증명쿼럼, BTC 앵커링). **설계 핵심**: `core/circuit`(merkle·commitment·batch-commit·cmp·poseidon)이 *이미* 의미-중립 커널(4모델+`core/alpha` 공유; 유일 누수 = `merkle.go→core/spec.AccountTreeDepth` 상수) → "추출"이 아니라 **공식화**; PoA = 커널 2nd 소비자 `core/reserves`. c4 = claim(`발표==Σ`, 양 기둥)/mechanism(RLC scatter-add, PoL만 — 유저 많고 희소) 두 겹 → PoA 는 포지션 소수·dense 라 **RLC 불필요(직접합)** + 평가(haircut/par) + 커버리지(≥issuance, public input). 운영 cadence(30s epoch vs 24h 배치) = **Profile 사안**(커널 단일 유지; c3 가 이미 epoch 메커니즘). **신규 게이트 G23**. **불변식**: PoL 4모델 r1cs byte-identical(차용 audit lock — 모든 단계 검증). Do-Not: 가짜 `L[k]` 욱여넣기(leaf 의미 왜곡)·free-floating new_base(인프라 재사용 상실). 사용자 결정: (1) 옵션(i) same-repo 커널 공식화 + 2nd 기둥 (2) 설계 doc-first (3) 이번 턴 S0 문서작업만. 코드 미착수, 브랜치 미생성. | `docs/M9_POA_PILLAR.md` |

## 5. Gate Register (go-forward)

closed gates(G1·G2·G4~G13·G17~G19)의 결정 트레일은 **frozen 문서**에. 아래는
forward-relevant open gate만.

| Gate | Track | Status | 결정 / 잔여 |
|---|---|---|---|
| **G3** ConstraintModule 공개 API freeze | v1/v2 | **closed (M8 S3 landed)** | **M8 S3** 가 2축 SDK 표면(interface+own AlphaInputs+BaseView+Specialize+Register) freeze 로 닫음 (`docs/M8_ALPHA_EXTENSIBILITY.md §3`). G22 하위 closure. |
| **G14** 사용자-facing verification 분배 | v1 | deferred | self-inclusion verifier. 첫 customer SLA pull. |
| **G16** Module composition compatibility | v1/v2 | **closed (M8 S2 landed; invariant 검토 절차=첫 multi-module customer)** | **M8 S2** 가 `ComposeModules`(Composite, sort+join ID) 구현 = 메커니즘 closure; invariant 호환성 검토 훅 = `docs/M8 §4` + `M8_CEREMONY_MATRIX.md §6`(첫 multi-module customer 시 reviewer 구체화). G22 하위 closure. |
| **G20** RiskPolicy operator pin (B-wire) | **v1** | deferred (pull) | B-core landed. 잔여 = profile.toml `[risk_policy] commitment` 필드 + snapshot-load reject. **(구) item 'T2 setup 재실행'은 D3로 소멸.** 첫 operator-enforced 정책 고객 전 close. |
| **G15** Prove-path GPU 가속 | → v2 | **superseded by G21** | GPU 영구 통합이 v2 재플랫폼에 흡수(§3 M4). |
| **G21** **Engine Sovereignty Pivot (v2)** | **v2** | **open (M1·M3·M2·M5·M6·M4·M2R R&D 전부 landed; 남은=외부 audit 펌 + 프로덕션 MPC ceremony 거버넌스 + cutover)** | upstream gnark v0.15 + 독자 Poseidon2(BN254 ready) + GPU + 독자 audit. **M2R Poseidon2 arity-적응 landed(2026-06-23)**: M2 rate-1 MD 회귀 수정(B-full = Merkle Compress + 단일 width-16 SAFE sponge), permutation upstream 재사용, t4 cap50/u8 986,919→492,411(−50.1%, 원조 −4.6% 하회), 4모델 full smoke green(`docs/M2R_POSEIDON2_ARITY.md`). **M4 GPU 통합 landed + EC2 검증(2026-06-23)**: deprecated WithIcicleAcceleration → upstream v0.15 accelerated/icicle 별도 백엔드 재배선(NewProvingKey+Prove seam, pk 임베드→.pk 불변, R13 fork-벤더 소멸). EC2 L4 실측: -tags icicle 빌드+GPU prove+verify OK, **prover-phase(warm) 5.13×@7M = R13 5.18×@4.4M 동일**(가속 보존), overall 3.41×, `-curve=all` 필요(`docs/M4_GPU.md`). **M6 독자 audit(readiness) landed(2026-06-23)**: audit scope manifest + soundness dossier + full-batch tamper fixture(t1 P1격리+경계/P2/binding, t3 P3 sentinel/haircut-≤; M3 §6 잔여 닫음). 외부 audit 펌 engagement + 프로덕션 MPC ceremony = 거버넌스(별도)(`docs/M6_AUDIT.md`). **M5 ceremony 리허설 landed(2026-06-23)**: 4모델 재-setup+full smoke roundtrip green, r1cs 회로정체성 manifest, 프로덕션 MPC ceremony 는 별도(`docs/M5_CEREMONY.md`). **M2 브랜치 landed(2026-06-23)**: 원조 Poseidon → upstream Poseidon2(host+circuit), 해시 정체성 변경(→M5), host==circuit 실증, 4모델 e2e green (`docs/M2_POSEIDON2.md`). **M1 브랜치 landed(2026-06-22)**: upstream gnark v0.15.0/gnark-crypto v0.20.1 이전 완료, 원조 Poseidon vendor(해시 정체성 보존), `*NOp`→sovereign helper, build/vet/test+4모델 e2e green (`docs/M1_MIGRATION_PLAN.md`). **M3 브랜치 landed(2026-06-22)**: 비교 재정식화 t4 −59.7%(목표 57.3% 초과), soundness 테스트+4모델 e2e green (`docs/M3_REFORMULATION.md`). **M0 de-risk(2026-06-22)**: Poseidon2-GKR(M3) **보류**(상한 ≤15%, 고정비 1-10M 상쇄, BN254 미성숙) → **비교 재정식화**(~46-57% 실측, 패턴 soundness 실증)로 COGS 레버 교체. 분해 불가(Poseidon 갭) 유지. cutover = `min(보안부채, prove-COGS deal-block)`. 상세 `docs/M0_DERISK_REPORT.md`. |
| **G22** **Alpha Extensibility / External Module Distribution (v2)** | **v2** | **closed (S1~S5 landed; 거버넌스 실행만 외부)** | 운영자가 base 회로 무수정으로 alpha 모듈을 **외부 repo 에서 작성·합성·주입**. ✅S1(last-mile 배선)·✅S2(`ComposeModules`)·✅S3(SDK 표면=G3)·✅S3b/S3c(witness·verify)·✅**S4**(외부 distribution: 레퍼런스 `examples/zkpor-alpha/` — 코어 밖 모듈이 `init()` 로 4모델 registry 자가등록 + distribution main 의 blank-import 로 컴파일-인 + `keygen.Run` 이 registry 로 resolve→회로 합성; **코어 0 변경**; seam_test = registry+compile-delta(+187)+full keygen.Run; `docs/02 §6.2` lock versioned 갱신)·✅**S5**(ceremony 매트릭스 `docs/M8_CEREMONY_MATRIX.md`: 키 정체성 4축 + capacity-not-in-name·composite-set 함정 + M7 신뢰모드 매핑 + 사전계산 거버넌스 프로세스 6단계 + composite invariant 훅). **동적 로딩(.so) 거부 lock 유지** — 확장은 모듈 거주지(in-repo→외부-repo)뿐. **G3·G16 하위 closure 완료**. 단일 소유(BetweenBits=회로·키) → 외부 repo = 신뢰격리 아닌 frozen-코어 byte-stability/릴리스 분리. **잔여=거버넌스 실행(코드 아님)**: 실제 외부 repo·원격 배포(엔진 모듈경로가 v1 라인 `zk-pos-ext` → v2 버전핀에 rename/`replace`/publish + `GOPRIVATE` 선결) + 분산 production MPC ceremony 실행(G21 공유). `docs/M8_ALPHA_EXTENSIBILITY.md`. |
| **G23** **Two-Pillar PoR: PoA (Reserve-Side) Pillar (v2)** | **v2** | **open (S0~S3-circuit/host + poa.t2 landed; S3-snapshot/S4/S5 미착수)** | 단일 PoL 엔진 → 2-기둥(PoL+PoA, 커널 공유) 솔벤시 플랫폼. 주권(G21)·확장성(G22)과 직교. **동기**: 스테이블코인 발행 PoR(per-holder=No)은 발행량이 단일 신뢰가능 숫자라 체인이 PoS 제공 → 엔진 부채-기계 슬롯이 빔; 실제 작업 = 자산측 PoA(준비금 ≥ 발행). 트리거 = iMKRW reserve-PoR 데모. **설계**: `core/circuit` = 이미 의미-중립 커널(4모델+alpha 공유) → 공식화(추출 아님) + 2nd 소비자 `core/reserves`; c4 claim(양 기둥)/mechanism(RLC, PoL만) → PoA 는 dense 라 RLC 불필요(직접합)+평가(haircut)+커버리지(≥issuance public input); cadence = Profile. **불변식**: PoL r1cs byte-identical(차용 audit lock). 단계: **✅ S0(doc 비준)·✅ S1(커널 공식화 = `core/circuit`→`core/kernel` rename + `merkle.go` core/spec 디커플 + generic 네이밍; price/shape는 core/spec 유지; **PoL 4모델 r1cs byte-identical 검증**)** → **✅ S2(poa.t1 회로 골격 = `core/reserves/t1_simple_reserve`: leaf+fold+커버리지+alpha seam+transition statement; NbConstraints=3513, PoA 첫 r1cs `8b121adf…`, noop zero-cost, PoL r1cs 불변)** → **✅ S3-host(poa.t1 `host/reserve.go` host==circuit + e2e prove/verify+tamper)** → **✅ poa.t2(`t2_static_haircut_reserve` haircut 모델, iMKRW 충족; NbC=3709, r1cs `4a1601f8…`)** → S3-snapshot(CSV)→S4(keygen, M7 MPC+M4 GPU 재사용)→S5(e2e+PoA audit scope). `docs/M9_POA_PILLAR.md`. |

### Gate → Track
```text
G3, G16  --> M8(v2, 설계) 가 하위 closure (ConstraintModule API + composition)
G14      --> 첫 customer SLA (v1 Track 1)
G20      --> 첫 operator-enforced 정책 고객 (v1 Track 1, B-wire 2-items)
G15      --> superseded → G21 (v2)
G21      --> v2 분리 fork. R&D 지금 시작, cutover 트리거-게이트.
G22      --> v2 알파 확장성(M8) = closed. S1~S5 landed; 거버넌스 실행만 외부(G21 공유).
G23      --> v2 2-기둥 PoR(M9) = open. S0 doc 비준 landed; S1~S5 코드 미착수. PoA 자산측 기둥, 커널 공유, PoL r1cs 불변.
```
