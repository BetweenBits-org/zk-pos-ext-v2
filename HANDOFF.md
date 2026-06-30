# HANDOFF.md — zkpor **v2** (Sovereign Engine, private line)

이 문서는 **v2 라인**의 현재 시점 인수인계다. v2 는 `zk-pos-ext` v1 을 fork 한
**분리·비공개 노선**이며, 최종 목표(독자 엔진)로 공격적 R&D 를 진행한다. 작업
시작 전 source priority 상위 문서(특히 `PRODUCTION_ROADMAP.md §3` = G21)를 먼저 읽는다.

## 이 repo 의 정체

- **repo**: `BetweenBits-org/zk-pos-ext-v2` (**PRIVATE**).
- **시드**: `zk-pos-ext` v1 `main @ 0295049` 에서 clone (2026-06-22). v1 코드·문서·
  히스토리 전체를 그대로 받은 상태.
- **v1 과의 관계**: v1(`zk-pos-ext`, **PUBLIC**)은 **frozen** — 빌린 신뢰(Binance
  lineage)로 영업. v2 는 거기서 발산하는 sovereign 라인. **두 repo 는 merge-back
  하지 않는다.**

## North star (definition of done)

> **독자 audit** + **upstream gnark v0.15** + **독자 Poseidon2 stack(host+circuit)** +
> **회로 산술 최적화(비교 재정식화)** + **GPU 영구 통합** = **최저 prove-COGS 의 독자 신뢰 PoR 엔진.**
>
> *(M0 de-risk 반영: Poseidon2-GKR → 비교 재정식화 교체. `docs/M0_DERISK_REPORT.md`.)*

근거·왜-분해불가(Poseidon 갭)·트리거는 `PRODUCTION_ROADMAP.md §3`, gate **G21**.

## Milestone chain

```
M0  de-risk spikes        ✅ 완료 (2026-06-22) — A/B/C, `docs/M0_DERISK_REPORT.md`
      A: 해싱 비지배(Merkle ~2-15%); B: BN254 Poseidon2 ready·GKR 미정당; C: 비교 재정식화 46-57%
  → M1  upstream gnark v0.15 base  🟢 브랜치 landed (`v2/m1-upstream-gnark-v015`)
        — gnark v0.15.0 + gnark-crypto v0.20.1, fork replace 제거, 원조 Poseidon
          vendor, `*NOp` 비교자 → sovereign helper. build/vet/test + 4모델 e2e green.
  → M2  독자 Poseidon2 stack  🟢 브랜치 landed (`v2/m2-poseidon2-stack`)
        — host(gnark-crypto v0.20)+circuit(gnark v0.15) Poseidon2 MD, host==circuit 실증.
          원조 Poseidon vendor 제거. 해시 정체성 변경(→M5 ceremony). 4모델 e2e green.
  → M3  회로 산술 최적화: 비교 재정식화  🟢 브랜치 landed (`v2/m3-comparison-reformulation`)
        — ≤/strict</sentinel → rangecheck(차이). t4 −59.7% 실측(목표 57.3% 초과).
          soundness 테스트 + 4모델 e2e green. `docs/M3_REFORMULATION.md`. [(구) Poseidon2-GKR = 보류]
  → M5  ceremony 리허설  🟢 브랜치 landed (`v2/m5-ceremony-rehearsal`)
        — 4모델 재-setup + full smoke roundtrip green (새 스택). r1cs 정체성 manifest.
          프로덕션 MPC ceremony 는 별도(거버넌스/EC2). `docs/M5_CEREMONY.md`.
  → M6  독자 audit (readiness)  🟢 브랜치 landed (`v2/m6-audit`, M5 위)
        — audit scope manifest + soundness dossier + full-batch tamper fixture
          (t1: P1 격리+경계/P2/binding, t3: P3 sentinel/haircut-≤). M3 §6 잔여 닫힘.
          외부 audit engagement + 프로덕션 MPC ceremony 는 거버넌스(별도). `docs/M6_AUDIT.md`.
  → M4  GPU 영구 통합 (upstream icicle v3.2.2)  🟢 브랜치 landed + EC2 검증 (`v2/m4-gpu-icicle`, M6 위)
        — deprecated WithIcicleAcceleration → upstream v0.15 accelerated/icicle
          backend 재배선. EC2 L4 실측: -tags icicle 빌드+GPU prove+verify OK,
          **prover-phase(warm) 5.13×@7M = R13 5.18×@4.4M 동일**(가속 보존),
          overall 3.41×. `-curve=all` 필요 발견. `docs/M4_GPU.md`.
  → M2R 독자 Poseidon2 arity-적응 (B-full)  🟢 브랜치 landed (`v2/m2r-poseidon2-arity`, M4 위)
        — M2 rate-1 MD 회귀 수정: (A) Merkle 2-to-1 = upstream Compress(1 perm),
          (B) 그 외 전부 = 단일 width-16 SAFE sponge(c=2/r=14). permutation 미수정(upstream
          재사용). t4 cap50/u8 986,919→**492,411**(−50.1%, 원조 −4.6%); per-user 61.6k→31.0k.
          4모델 full smoke + r1cs manifest 갱신. `docs/M2R_POSEIDON2_ARITY.md`.
  → M7 두-모드 trusted setup (MPC ceremony 도구)  🟢 브랜치 landed (`v2/m7-ceremony-tooling`, M2R 위)
        — setup 모드 2종 지원: 단독(`pkg/keygen` groth16.Setup, 기존) + MPC(`pkg/ceremony`,
          gnark mpcsetup Phase1+Phase2 in-process 다자 리허설). 동일 산출물 + provenance
          sidecar(`core/setupmeta`, 3-mode, r1cs_sha=manifest 앵커). de-risk 게이트 green
          (다자 키가 prove+verify·거짓거부). own-Phase1 느림→PoT 재사용은 다음 슬라이스.
          분산 운영(실제 다자·공개 beacon·transcript)은 거버넌스. `docs/M7_CEREMONY_TOOLING.md`.
  → M8 알파 확장성 (외부 모듈 SDK)  🟢 landed — S1~S5 전부, G22 closed (`v2/m8-alpha-extensibility`, M7/main 위, 미merge)
        — 주권(G21·COGS)과 직교한 확장성 축(게이트 G22). 운영자가 base 회로(t1~t4)
          무수정으로 customer/regulator 추가 제약(alpha)을 작성·합성·주입.
          ✅ S1 last-mile 배선(`NewCircuit`+moduleID; empty면 b.module=nil) + t2/t3 registry 대칭.
          ✅ S2 ComposeModules(Composite, sort+join ID, N=1 identity) = G16 메커니즘.
          ✅ S3 2축 SDK(`core/alpha`: AlphaInputs × BaseView{Universal|Model} + Specialize) = G3.
          ✅ S3b 회로 메커니즘 + S3b-2 sidecar 파서/projection +
             S3b-2b 모델별 witness 배선·e2e(`d056677`): `alpha.Values` gob carrier,
             `pkg/witness` sidecar→`buildBatch` 투영, t1 e2e prove+verify(42)/거부(43).
          ✅ S3c public-input verify 배선(`4187c1f`): `Alpha.Public`=public input(§4)이라
             A1 프로버 self-verify(`DecodeAndProve`)·A2 독립 verifier 재투영 모두 값 공급 +
             `Specialize.Shape` forwarding. no-extension=nil → 정체성 불변.
          ✅ S4 외부 repo distribution(2026-06-26): 레퍼런스 `examples/zkpor-alpha/`
             (universal 모듈 `acme.regulator_daily_cap_v1` 4모델 자가등록 + `cmd/zkpor-keygen`
             한-줄 blank-import + seam_test). 시밍 증명: registry 4모델 + compile-delta
             base 134958→+187 + full keygen.Run 산출물. **코어 0 변경**. `docs/02 §6.2` lock 갱신.
          ✅ S5 ceremony 매트릭스 doc(`docs/M8_CEREMONY_MATRIX.md`): 키 정체성 4축 +
             capacity-not-in-name·composite-set 함정 + M7 신뢰모드 매핑 + 사전계산 거버넌스
             프로세스 6단계 + composite invariant 훅(G16). → **M8 S1~S5 전부 landed, G22 closed.**
          r1cs 정체성 no-extension 4모델 보존(호스트 배선 r1cs-중립; t4 Println cruft 제거 `85cda088`).
          `docs/M8_ALPHA_EXTENSIBILITY.md`.
  → M9 2-기둥 PoR: PoA(자산측) 기둥  📐 S0 게이트 비준 (설계 doc-first, 코드 미착수) (`docs/M9_POA_PILLAR.md`, 브랜치 `v2/m9-poa-pillar`)
        — 주권(G21)·확장성(G22)과 직교한 **정체성 확장**(게이트 **G23**): 단일 PoL 엔진 →
          2-기둥(PoL+PoA, 커널 공유). PoS+PoA=PoR 에서 스테이블코인 발행(per-holder=No)은
          발행량이 단일 신뢰가능 숫자라 체인이 PoS 제공→엔진 부채-기계 슬롯이 빔; 실제 작업
          = 자산측 **PoA(준비금 ≥ 발행)**. 트리거 = iMKRW reserve-PoR 데모.
          ✅ S0(비준)+S1(커널 공식화) landed: `core/circuit`→`core/kernel` rename + `merkle.go`
          core/spec 디커플(depth 파라미터화) + `Account*`→generic; PoL r1cs byte-identical 검증. S2~S5 미착수.
```

## Current State (2026-06-30 — M1·M3·M2·M5·M6·M4·M2R·M7·M8 landed(**G22 closed**); **M9 2-기둥 PoR(PoA): S0~S3(부분)+poa.t2 landed**(커널 `core/kernel` + poa.t1 회로+host(e2e prove/verify) + **poa.t2 haircut 모델**(iMKRW 충족); PoL 4모델 r1cs byte-identical 유지; S3-snapshot/S4/S5 미착수, 게이트 **G23 open**))

- **M0 de-risk 완료** (커밋 `16758c2` + roadmap 반영): spike A/B/C. 결론 —
  M3(Poseidon2-GKR) 보류, M2(BN254 Poseidon2) 유지, **비교 재정식화**(46-57%
  실측)를 COGS 레버로 채택. 상세 `docs/M0_DERISK_REPORT.md`.
- **M1 upstream 이전 = 브랜치 `v2/m1-upstream-gnark-v015` 에 landed** (커밋
  `62fd1fa`·`ed33098`·`7bbc71c` + go.mod bump). 계획·결정·잔여 = `docs/M1_MIGRATION_PLAN.md`.
  - **stack**: bnb fork(gnark v0.10) → **upstream gnark v0.15.0 + gnark-crypto v0.20.1**.
    replace 디렉티브 제거. `go` directive 1.22 → **1.25.7**(gnark-crypto 요구).
  - **주권**: 원조 Poseidon(host `core/poseidon`, circuit `core/circuit/poseidon`)
    vendor + KAT freeze; fork `*NOp` 비교자 → sovereign `core/circuit/cmp.go`.
  - **검증**: `go build`/`vet`/`test -short` green; 4모델 setup + t1 e2e(prove/verify) green.
  - 보류(M1 시점): GPU/icicle = M4(`prove_icicle.go` 미변경). 재-ceremony = M5.
- **M3 비교 재정식화 = 브랜치 `v2/m3-comparison-reformulation`(M1 위) 에 landed**
  (커밋 4슬라이스). 계획·soundness 감사 = `docs/M3_REFORMULATION.md`.
  - `core/circuit/cmp.go`: `AssertLessOrEqual`/`AssertLess` body = `r.Check(차이)`
    (공유 rangechecker). 27 비교 사이트(≤21 + asset-order 4 + sentinel 2) 재정식화.
    `Cmp`(3-way) 제거. P3 sentinel 동치 증명 = 문서 §2-P3.
  - **결과**: t4 tier50/u8 **1,282,817 → 516,411 (−59.7%)**; per-user −57.5%(asymptotic).
    목표 57.3% 초과. setup/prove 가속(t4 169s vs 316s).
  - **검증**: build/vet/test-short + per-pattern soundness 테스트 + 4모델 e2e green.
  - **잔여**: full-batch 적대적 tamper fixture = M6 audit 범위(문서 §6).
- **M2 독자 Poseidon2 stack = 브랜치 `v2/m2-poseidon2-stack`(M3 위) 에 landed**
  (커밋 3슬라이스). 계획·de-risk = `docs/M2_POSEIDON2.md`.
  - host `core/poseidon`(gnark-crypto v0.20 poseidon2 MD) + circuit `core/circuit/poseidon`
    (gnark v0.15 poseidon2 MD). 공개 API 유지(75 call site 무변경). 원조 Poseidon
    vendor·constants 삭제(~1MB). **host==circuit 실증**(arity 1..15, KAT).
  - **해시 정체성 변경**(account-leaf/SMT/commitment = Poseidon2): KAT 재freeze.
    회로 하드코딩 `EmptyAccountLeafNodeHash` 4모델 → Poseidon2 값(`22f50b93…`) 갱신
    (M5 ceremony 체크리스트 = 이 상수). 상세 문서 §3.1.
  - **검증**: build/vet/test-short(29) + host==circuit guard + 4모델 e2e green.
- **M5 ceremony 리허설 = 브랜치 `v2/m5-ceremony-rehearsal`(M2 위) 에 landed**
  (커밋 슬라이스). 계획·runbook·manifest = `docs/M5_CEREMONY.md`.
  - **4모델 전부 재-setup + full smoke roundtrip green** (`smoke.sh`: keygen→witness→
    prover[groth16]→verifier[chain check]→userproof→verifier -user), Docker/MySQL, cap5/5_10.
    새 sovereign 스택(M1+M2+M3)으로 일관 동작.
  - **회로 정체성 manifest**(r1cs SHA-256, 결정적): t1 `891887d2…`/t2 `c90a4722…`/
    t3 `3adee615…`/t4 `a41629c0…`. vk 는 toxic-waste 비결정 → **프로덕션 trust-root=MPC vk**.
  - full smoke 가 검출·수정한 **2번째 해시정체성 상수**: `pkg/verifier.emptyAccountTreeRootHex`
    → Poseidon2 `195bfc9abc…`(e2e 는 verifier chain check 미실행 → smoke 만 검출). +하네스 fix.
  - **잔여 = 프로덕션 MPC ceremony**(다자 contribution, EC2 production shape, 공개 vk 배포) = 별도 거버넌스.
- **M6 독자 audit(readiness) = 브랜치 `v2/m6-audit`(M5 위) 에 landed**
  (커밋 3슬라이스). 계획·scope·dossier = `docs/M6_AUDIT.md`.
  - **audit scope manifest**(§2): 회로 정체성(M5 r1cs SHA 4모델), Poseidon2 해시상수,
    public statement(`BatchCommitment`), in/out-of-scope(omission 은 out — zk 단독 보장 불가).
  - **soundness dossier**(§3): M3 항등식·M2 host==circuit·commitment 바인딩·보장경계를
    외부 감사인용 단일 인덱스로 통합.
  - **full-batch tamper fixture**(§4, M3 §6 잔여 닫음): `TestT1FullBatchTamperRejection`
    (P1 격리+debt==equity 경계 accept, P2, commitment, root) + `TestT3FullBatchTamperRejection`
    (P3 sentinel = CollateralIndex 상향위조→collDiff<0 wrap, t3-≤ haircut). host `buildBatch`
    가 해시·root·commitment 를 정직 재계산 → 단일 tamper 가 유일 불일치(격리). 재정식화
    3패턴(P1·P2·P3)+2바인딩 전부 적대적 reject 실증. build/vet/test green.
  - **잔여(거버넌스/외부)**: 외부 audit 펌 engagement + 프로덕션 MPC ceremony.
    per-model t2/t4 전용 fixture 는 외부 audit 하네스(실제 testdata) 범위 — 패턴은
    공유 helper(`core/circuit/cmp.go`) 등가로 커버.
- **M4 GPU 통합 = 브랜치 `v2/m4-gpu-icicle`(M6 위), seam landed**. 계획·EC2 절차 = `docs/M4_GPU.md`.
  - **v0.15 API 변경**: M1 upstream 이전이 GPU 경로를 바꿈 — deprecated
    `backend.WithIcicleAcceleration()`(v0.15 런타임 에러) → 별도 백엔드
    `backend/accelerated/icicle/groth16`(독자 Prove + device-pointer pk).
  - **seam 재배선**: `core/host/prove_{cpu,icicle}.go` = `ProverOptions()` 제거 →
    `NewProvingKey`+`Prove` 2함수. 4 prover_runner + `pkg/prover/load.go` pk-load
    + go.mod `icicle-gnark/v3 v3.2.2`(indirect, tag-gated). icicle pk 가 표준 pk
    임베드 → `.pk`·trusted-setup 불변. R13 fork-벤더 미결정 = upstream 채택으로 소멸.
  - **검증(CPU)**: build/vet/test-short + t1 e2e + M6 tamper green.
  - **검증(GPU, part B 완료)**: 새 EC2 L4(g6.4xlarge, us-east-1) 실측 — `-tags icicle`
    빌드+링크 OK, `TestT1GPUProveSmoke`(GPU prove+verify) PASS, `TestT1GPUProveScale`(7.0M):
    **prover-phase(warm) 5.13× = R13 5.18×@4.4M 동일**(가속 보존; CPU 16.65s→GPU 3.25s),
    overall 3.41×(witness-solve 2.3s 희석). `gpu_smoke_test.go`(//go:build icicle, solve
    분리+warm 2회차) 추가. **핵심 발견**: upstream dispatcher 가 4커브 import →
    `bootstrap-gpu.sh` `-curve=all` 필요(bn254-only 면 링크 실패). 박스 **stop**(종료 아님;
    key `zkpor-m4-gpu`/SG `sg-0fbe9968ad966b4a8`/instance `i-0072da3581fae86f1` 잔존 — 정리 시 삭제).
  - ⚠️ `go mod tidy`(tag 없이) 가 icicle dep strip → 재-`go get` 필요.
- **G21 R&D 마일스톤 전부 landed**(M1·M2·M3·M5·M6·M4·M2R) + **M7 ceremony 도구**. 거버넌스
  잔여 = 외부 audit 펌 engagement + 프로덕션 MPC ceremony(분산 운영) — M7 이 도구·de-risk 제공.
  M1~M2R stack 은 main 에 머지·푸시(v0.3.0). M7 = 브랜치 `v2/m7-ceremony-tooling`(M2R/main 위, 미merge).

### M7 두-모드 trusted setup (ceremony 도구) = landed
setup 모드 2종 지원(사용자 결정): 단독(`pkg/keygen`) + MPC(`pkg/ceremony`). 동일 산출물
(`.pk/.vk/.r1cs`) + **provenance sidecar**(`core/setupmeta`, `.setup.json`, mode=single/
ceremony-rehearsal/ceremony, r1cs_sha=manifest 앵커). `cmd/ceremony` shim(keygen.NewCircuit
포트 주입). de-risk 게이트 green(다자 리허설 키가 prove+verify·거짓거부). 현재=in-process
리허설(M5 단독의 다자판); own-Phase1 실 shape 느림→**PoT 재사용**이 다음. 분산 운영(실제
다자·공개 beacon·transcript·attestation)은 거버넌스. `docs/M7_CEREMONY_TOOLING.md`.

### M8 알파 확장성 (외부 모듈 SDK) = landed (S1~S5 전부, G22 closed; 브랜치 `v2/m8-alpha-extensibility`, 미merge)
주권(G21)과 직교한 **확장성** 축(신규 게이트 **G22**). 운영자가 base 회로 무수정으로
customer/regulator alpha 제약을 작성·합성·주입. 설계 = `docs/M8_ALPHA_EXTENSIBILITY.md`
(§3 = 2축 모듈 모델 lock). **build/vet/test 전부 green.** S1~S5 전부 landed(S4=`examples/zkpor-alpha/` distribution 시밍; S5=`docs/M8_CEREMONY_MATRIX.md` 키 거버넌스). **G22 closed** — 거버넌스 실행(분산 MPC·실제 외부 repo 배포)만 외부.
- ✅ **S1**(`d82a029`): keygen `NewCircuit(+moduleID)` 배선(empty면 `b.module=nil` 유지 →
  no-extension 무변경; non-empty면 `host.NewConstraintModule`→`SetConstraintModule`).
  **발견**: prover 등은 keygen r1cs 소비(회로 재compile 안 함) → S1=keygen-only. t2/t3 host
  registry/noop 부재 → 4모델 대칭 추가.
- ✅ **S2**(`858e169`): 4모델 `host.ComposeModules`(Composite, ID=sorted+join"+", N=1 identity,
  Define=sorted emit → ceremony 키 인자순서 무관) = **G16 메커니즘**.
- ✅ **S3**(`5ce9162`): **2축 SDK** — `core/alpha`(AlphaInputs × BaseView{UniversalBase agnostic /
  `<model>spec.Context` typed}) + `AsUniversal`/`Specialize`(universal 1회작성→아무모델, T4→T1은
  컴파일 차단 유지) = **G3**. noop+6 mock 갱신.
- ✅ **S3b 회로 메커니즘**(`7a77f03`): 4 circuit에 `Alpha alpha.AlphaInputs` witness 필드 +
  Shape/`MakeInputs` sizing(keygen) + 데모(own.Public[0]==42 → 42 satisfy/43 violate).
- ✅ **S3b-2 파서/projection core**(`d547776`): `core/snapshot/alphasidecar` `Parse`+`Project`
  (EAV manifest/values → 값, scope→slot, field_name 정렬, 4 테스트).
- ✅ **S3b-2b 모델별 witness 배선 + e2e**(`d056677`): gob-safe `alpha.Values`(`*big.Int`) carrier
  (`Project`→Values, nil-safe `Plan`); 4모델 `BatchCreateUserWitness.Alpha`+회로 `Assign()`;
  `witness_runner`가 `AlphaPlan`을 `buildBatch`로 스레딩(batch별 투영); `pkg/witness`가 모듈
  지정 시 snapshot opener에서 sidecar 파싱→Shape 해석→Plan 주입. **moduleID="" → nil Plan →
  정체성 불변**(호스트 배선 r1cs-중립). t1 e2e: 42 prove+verify/43 거부, +1 제약, gob 라운드트립.
- ✅ **S3c public-input verify 배선**(`4187c1f`): `Alpha.Public`=public input(§4)이라 A1 프로버
  self-verify(`DecodeAndProve`)·A2 독립 verifier 재투영(`Options.AlphaSidecar`→`NewVerifyPublicWitness`,
  `cmd/verifier`=`osvfs.Dir(user_data_dir)`) 모두 값 공급 + `Specialize.Shape` forwarding(universal
  자기입력 모듈 keygen sizing). e2e가 `DecodeAndProve`+`NewVerifyPublicWitness` 경로로 실증.
- ⚠️ **r1cs 정체성 gotcha**(`d610d1e`): t4 회로 디버그 `api.Println` 2줄이 gnark `file:line`
  LogEntry를 r1cs에 박음 → 라인 시프트에 t4만 변함. **제거**(제약 0개 변화) → t4 매니페스트
  `0653318e…`→**`85cda088…`** 1회 재기준화(`docs/M2R §9.1`). 이후 struct 변경이 해시 불변.
- ✅ **S4 외부 repo distribution**(2026-06-26): 신규 트리 `examples/zkpor-alpha/` = 외부
  distribution repo 의 in-repo 대역. `alphamodules/regulatorcap.go`(universal 모듈
  `acme.regulator_daily_cap_v1`, own public input=per-user debt cap + `UniversalBase`
  read, `init()` 가 4모델 `Specialize` 자가등록) + `cmd/zkpor-keygen`(코어 `cmd/keygen`
  복제 + 한-줄 blank-import) + `profile/regulator_cap.toml` + `seam_test.go`. **시밍 증명**:
  4모델 registry + `NewConstraintModule` resolve + Shape 전달 / `keygen.NewCircuit`
  compile-delta **base 134958→135145(+187)** / full `keygen.Run` 산출물(module id 인코딩).
  **코어 0 변경**(no-extension 정체성 보존). `docs/02 §6.2` lock versioned 갱신.
  실제 외부 repo·원격 배포 = 별도 거버넌스(모듈경로/`GOPRIVATE` 선결, README).
- ✅ **S5 ceremony 매트릭스 doc**(2026-06-26) → `docs/M8_CEREMONY_MATRIX.md`: 키 정체성 4축
  (model×module-or-composite×capacity×shape) + 함정(capacity 키 이름 미인코딩·composite=멤버집합)
  + M7 신뢰모드(single/rehearsal/ceremony) 매핑 + 사전계산 거버넌스 프로세스 6단계(pull-driven)
  + composite invariant 훅(G16). 실제 분산 MPC 실행·구체 약정 목록 = 거버넌스(G21 공유).
- 🟡 **잔여(거버넌스/외부, M8 코드 아님)**: 실제 외부 repo 생성·원격 배포(모듈경로/`GOPRIVATE` 선결) ·
  분산 production MPC ceremony 실행 · (S3b-2b 범위 외: PerUser/PerAsset private 입력 회로 e2e —
  투영은 alphasidecar 단위테스트 커버; 단독 verifier RunBatch 통합 = smoke.sh).

### M9 2-기둥 PoR: PoA(자산측) 기둥 = S0 게이트 비준 landed (설계 doc-first, 코드 미착수; 브랜치 `v2/m9-poa-pillar`)
주권(G21)·확장성(G22)과 직교한 **정체성 확장**(신규 게이트 **G23**): 단일 PoL 엔진 → 2-기둥
(PoL+PoA, 커널 공유) 솔벤시 플랫폼. 설계 = `docs/M9_POA_PILLAR.md`.
- **동기**: PoS+PoA=PoR 에서 엔진은 부채측(PoL)만. 스테이블코인 발행(per-holder=No)은 발행량이
  단일 신뢰가능 숫자(온체인 `totalSupply`/거버넌스)라 체인이 PoS 를 대신 제공 → 엔진 부채-기계
  (c1~c4 계정트리+합등식) 슬롯이 빔; 실제 작업 = 자산측 **PoA(준비금 ≥ 발행)** = 엔진 미수행 반쪽.
- **트리거**: iMKRW reserve-PoR 데모(`http://15.165.47.240:3100/`: 현금+국고채≤1y+RP, 105% 초과담보,
  준비금 머클루트 30s 재계산, 2-of-3 MPC 증명쿼럼, BTC 앵커링) = 자산측 PoR 콘솔(엔진 안 다루는 반쪽).
- **설계 핵심**: `core/kernel`(구 `core/circuit`; merkle·commitment·batch-commit·cmp·poseidon)이 *이미*
  의미-중립 커널(4모델+`core/alpha` 공유; 유일 누수였던 `merkle.go→core/spec.AccountTreeDepth`는 S1에서
  depth 파라미터화로 제거) → "추출"이 아니라 **공식화** + 2nd 소비자 `core/reserves`. c4 = claim(`발표==Σ`, 양 기둥)/mechanism(RLC scatter-add,
  PoL만 — 유저 많고 희소) 두 겹 → PoA 는 포지션 소수·dense 라 **RLC 불필요(직접합)** + 평가(haircut)
  + 커버리지(≥issuance, public input). cadence(30s epoch vs 24h 배치)=**Profile 사안**(커널 단일; c3=epoch).
- **✅ S0(doc 비준)**: `docs/M9_POA_PILLAR.md`(설계 전문) + `PRODUCTION_ROADMAP.md`(마일스톤 M9·D18·
  Gate G23·track) + `01`/`02` callout. M8 채택 패턴(D15)과 동일(신규 마일스톤 doc-first).
- **불변식**: PoL 4모델 r1cs byte-identical(차용 audit lock — S1+ 모든 단계 검증). Do-Not: 가짜
  `L[k]` 욱여넣기(leaf 의미 왜곡)·free-floating new_base(인프라 재사용 상실).
- ✅ **S2 landed**: `core/reserves/t1_simple_reserve/{spec,circuit}` = poa.t1 회로 골격
  (`BatchReserveCircuit`: leaf=`Poseidon(CustodianID,Amount,AttestationCommit)`, balanced Merkle fold,
  커버리지 base `issuance≤Σreserve`, transition-shape `kernel.BatchCommitment`, model-typed ConstraintModule
  +Context+noop). **NbConstraints=3513, PoA 첫 r1cs `8b121adf…`**(audit-lock 후보), noop zero-cost, PoL t1
  r1cs `a2958c1b` 불변 확인. 설계 lock = M9 doc §10.
- ✅ **S3 (poa.t1 host) landed**: `core/reserves/t1_simple_reserve/host/reserve.go`(host==circuit
  leaf·balanced fold·BatchCommitment) + `BuildAssignment` + e2e(valid coverage prove+verify → host
  root/commitment가 회로와 일치 실증; over-issued = Prove 거부). snapshot CSV 파서 = 후속.
- ✅ **poa.t2 (`t2_static_haircut_reserve`) landed** (병행): poa.t1 + per-position `HaircutBp`(bp,
  **≤10000 cap**) + `ValuedAmount=Amount×bp/10000`(`CheckedDivByConstant`, floor=보수적) + 커버리지
  `ΣValued≥issuance`. NbConstraints=3709, r1cs `4a1601f8…`, noop zero-cost. **iMKRW 데모 충족 모델.**
- 🟡 **잔여(코드 미착수)**: S3-snapshot(현금 포지션 CSV 파서)→S4 keygen(`zkpor.t1_simple_reserve.<shape>`,
  M7 MPC+M4 GPU 재사용)→S5 e2e+PoA audit scope.
- **S1 상세**: `core/circuit`→`core/kernel`(29 import+alias 정리), `merkle.go` core/spec-free(depth=`len(proofSet)`),
  `IndexToMerkleHelper`/`BatchCommitment` generic. **price/shape는 `core/spec` 유지**(공유 frozen 계약;
  batch_shape=PoL-shaped, PoA는 별도 ReserveShape) — M9 doc §3.3 원안 정정. r1cs 검증: t1 `a2958c1b…` 외 4모델 동일.
- **Open Q**(`docs/M9_POA_PILLAR.md §9`): 커널 경계 범위 / reserve_model 카탈로그화 / PoA 트리 깊이
  / issuance↔온체인 totalSupply 대조 경로 / 런타임 분리 profile / PoA 신규 audit scope.

### ✅ M2-revision (Poseidon2 rate-1 회귀 수정) = landed (B-full)
M4 part-B 에서 발견한 회귀(M2 가 Poseidon2 를 gnark 기본 width-2 rate-1 MD 로 깔아 입력당
perm 1회 → 해시 제약 ~2배, M3 재정식화 이득 상쇄)를 **B-full 로 수정 완료**.
- **구현**: (A) Merkle 2-to-1 = upstream `Compress`(1 perm); (B) leaf·commitment 등 그 외
  전부 = **단일 width-16 SAFE sponge**(c=2/r=14). permutation 은 upstream 재사용(미수정);
  손-구현은 sponge 한 가지(safeparams 의 컴파일타임 단사 tag = IO-pattern+domain+param).
  공개 API 무변경(75 call-site 무수정). `docs/M2R_POSEIDON2_ARITY.md`.
- **회수 실측**(tools/hashshare, t4 cap50): 총제약 @u8 986,919(M2)→**492,411**(−50.1%, 원조
  516,411 대비 −4.6% 하회); per-user slope 61.6k→**31,009**(−49.7%, 원조 32.7k 하회). 회귀
  완전 회수 + 원조 미세 하회. production 64M-shape → ~48.1M(A100급)에서 ~25M대(L40S급) 복귀.
- **검증**: build/vet/test-short green; 3중(perm cross-impl KAT + SAFE trace + host==circuit
  arity 1..100); t1 full e2e prove + M6 tamper green; **4모델 full smoke green**(verifier chain
  check 포함). 상수 갱신: `EmptyAccountLeafNodeHash`(×4)=`1bb3780c…edcca`,
  `emptyAccountTreeRootHex`=`146f0d04…b84f`. r1cs manifest = `docs/M2R_POSEIDON2_ARITY.md §9.1`.
- **잔여 = 프로덕션 MPC ceremony**(M5 §5 와 동일, 거버넌스/인프라). 본 변경 추가비용 0(M5=리허설).
- 측정 도구: `tools/hashshare`, `tools/cmpcost`. EC2 GPU 박스 `i-0072da3581fae86f1` **stopped**
  (production-scale GPU prove 재측정 시 재가동; 미정리 시 terminate).

## 가드레일 (PRODUCTION_ROADMAP.md §3)

1. **de-risk-first** — M0 전에 GKR 본작업 금지.
2. **capacity-cap** — v2 가 v1 first-customer 지원(B-wire/onboarding)을 굶기지 않음.
3. **마일스톤 규율** — 분기 검증 게이트. 출시 deadline 없는 research 표류 방지.

## 인계된 결정 (v1 재편 D1~D6, 2026-06-22)

- **T2 trusted setup 재실행 = 소멸** → v2 의 전 모델 재-ceremony(M5)가 흡수.
- **GPU 영구 통합 = v2** (M4). **gnark 보안권고 remediation = v2** (M1 upstream 이전과 불가분).
- v1 은 frozen, v2 cutover 는 `min(보안부채 강제, prove-COGS deal-block)` 트리거.

## Source Priority (v2)

1. `core/spec/*` 코드 (frozen 계약 — v1 에서 상속, v2 에서 재플랫폼 대상).
2. `docs/01-project-context.md` — 컨셉/strong guarantee.
3. **`PRODUCTION_ROADMAP.md §3` (G21)** — v2 sovereign 계획.
4. **본 HANDOFF** — v2 현재 시점.
5. `PRODUCTION_ROADMAP_v1_FROZEN.md` — v1 이력(closed gate 트레일).
