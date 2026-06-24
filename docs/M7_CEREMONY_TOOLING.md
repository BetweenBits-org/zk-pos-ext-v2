# M7 — Two-mode trusted setup: single-party + MPC ceremony tooling

**시점**: 2026-06-24 · **게이트**: `PRODUCTION_ROADMAP.md §3` G21 (프로덕션 MPC ceremony de-risk) · **브랜치**: `v2/m7-ceremony-tooling` (M2R tip 위)
**선행**: M5(단독 setup 리허설), M2R(회로 정체성 manifest). 관련: gnark `backend/groth16/bn254/mpcsetup`

## 0. 목표 / 결정

엔진이 **두 trusted-setup 모드를 모두 지원**한다 (사용자 결정 2026-06-24):

- **단독(single-party)** — `pkg/keygen` 의 `groth16.Setup` 1회. 빠름. toxic waste = 한 프로세스 로컬 난수. dev/staging·smoke·벤더신뢰 수용 고객용. (기존)
- **MPC ceremony** — `pkg/ceremony`. gnark Groth16 MPC(Powers-of-Tau Phase 1 + 회로 Phase 2), 참여자가 비밀 난수 주입 후 폐기. **1명만 정직해도 안전(1-of-N)**. 프로덕션·신뢰민감 고객용. (신규)

**핵심**: 두 모드는 **동일 산출물**(`.pk`/`.vk`/`.r1cs`)을 만든다 — prover/verifier 무변경. `.r1cs` 는 회로만 의존(모드 무관) → M5/M2R 정체성 manifest 공유. 차이는 *키를 어떻게 구웠나* 한 곳뿐이며, 이를 **provenance sidecar(`.setup.json`)** 로 명시 기록한다.

## 1. 구성 (기존 pkg/cmd 패턴 준수)

| 위치 | 책임 |
|---|---|
| `pkg/ceremony` | `RehearseCCS`(모델무관 코어: 컴파일된 ccs → Phase1+Phase2 in-process 다자 시뮬 → pk/vk) + `Run`(profile 구동, shape walk, 산출물+sidecar) |
| `cmd/ceremony` | 얇은 shim — flag·osvfs·signal. `keygen.NewCircuit` 를 **`CircuitBuilder` 포트로 주입** |
| `core/setupmeta` | 공유 `Provenance` sidecar + `.r1cs` SHA-256 해셔. **양 모드가 import**(core 층 → 같은-층 pkg import 회피, README §8) |
| `pkg/keygen` | 동일 sidecar 발행(mode `single`) → 모든 `.vk` 가 trust-model 기록을 동반 |

> **포트 주입**: `pkg/ceremony` 는 모델 dispatch 를 모른다 — `CircuitBuilder` 를 주입받아 모델무관. cmd 가 `keygen.NewCircuit` 를 끼운다(cmd→keygen = 하향, 규칙 준수).

## 2. 두 모드 비교

| | 단독 (`cmd/keygen`) | MPC (`cmd/ceremony`, 현재=리허설) |
|---|---|---|
| 산출 | `.pk/.vk/.r1cs` + `.setup.json`(mode=single) | **동일** + `.setup.json`(mode=ceremony-rehearsal) |
| toxic waste | 1 프로세스 로컬 난수 | 다자 주입·폐기 |
| 신뢰 | 운영자가 폐기했다고 믿어야 | 1명만 정직하면 안전 |
| 속도 | 빠름 | 느림(own-Phase1) — §5 |

## 3. provenance sidecar (`<stem>.setup.json`)

`vk` 의 신뢰는 setup 에 종속 → **어느 trust-model 산물인지** 기록해야 audit 가능.

```json
{ "mode": "single | ceremony-rehearsal | ceremony",
  "model": "t1_simple_margin", "stem": "zkpor.t1_simple_margin.5_10",
  "r1cs_sha256": "218b11bb…",   // = M5/M2R 회로정체성 manifest 해시 (감사 회로 앵커)
  "domain_size": …, "nb_phase1": …, "nb_phase2": …, "beacon": "…", "note": "…" }
```
- `r1cs_sha256` 는 `.r1cs` 를 스트리밍하며 SHA-256 tee → `shasum -a 256 .r1cs` 와 동일 → **감사한 회로 == 키가 가리키는 회로** 사슬을 닫는다. (실측: keygen t1 = `218b11bb…` = M2R manifest 일치.)
- 3-mode 구분으로 **단일머신 리허설 키를 프로덕션 신뢰로 오인**하는 사고를 차단.

## 4. 검증

| 게이트 | 무엇 |
|---|---|
| `TestCeremonyProducesWorkingKeys` | 다자 MPC 리허설(Phase1×3·Phase2×2) → pk/vk 가 **참 명제 prove+verify + 거짓 public 거부**. = ceremony 가 동작·건전한 Groth16 키 생성 |
| `TestRunWritesTripletAndSidecar` | profile 구동 `Run` 전 경로(shape walk·주입 builder·산출물·sidecar) — tiny 회로 주입으로 즉시 |
| `TestRehearseCCSRejectsBadParams` | 기여자 수 검증 |
| keygen 실측 | mode=single sidecar, `r1cs_sha256` = M2R manifest 일치 |

## 5. 스코프 / 잔여

**현재 = in-process 리허설**(단일 머신 N참여자 시뮬). M5(단독 리허설)의 **다자판**으로, 도구를 검증하고 키를 만들지만 **프로덕션 신뢰 아님** — 참여자가 독립 당사자가 아니고 beacon 도 공개 무작위가 아님. sidecar 가 `ceremony-rehearsal` 로 명시.

**발견(중요)**: own-Phase1 은 실 shape(2^18+)에서 **비현실적으로 느림** → "프로덕션은 PoT 재사용" 교훈을 코드로 재확인.

**잔여(다음 슬라이스 / 거버넌스)**:
1. **PoT 재사용** — Phase-1 commons 를 공개 ceremony(Perpetual PoT) 파일에서 로드 → own-Phase1 생략. (엔진 작업)
2. **분산 운영** — `init/contribute/verify/seal` 분리 invocation, 실제 다자 파일 핸드오프, **공개 beacon**, transcript·attestation 공개. (거버넌스/인프라; 코어 wrapper 재사용)
3. 참여자 구성(거래소+벤더+독립 3자 ≥1) — 거버넌스.

## 6. 슬라이스 / 진행
| # | 슬라이스 | 상태 |
|---|---|---|
| 1 | `pkg/ceremony` 코어 + de-risk 게이트 | ✅ |
| 2 | `cmd/ceremony` shim + Run 검증 | ✅ |
| 3 | `core/setupmeta` provenance + keygen 동반 + 본 문서 | ✅ |
| 4 | PoT 재사용(commons 로드) | 대기 |
| 5 | 분산 운영(init/contribute/verify/seal) + 공개 beacon/transcript | 대기(거버넌스) |

- 2026-06-24 — 슬라이스 1~3 landed. 두 모드 setup(single + MPC 리허설), 동일 산출물 + provenance sidecar(3-mode), 회로정체성 앵커. de-risk 게이트 green. 브랜치 `v2/m7-ceremony-tooling`.
