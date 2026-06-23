# M5 — Ceremony Rehearsal (4-model re-setup)

**시점**: 2026-06-23 · **게이트**: `PRODUCTION_ROADMAP.md §3` G21, M5 · **브랜치**: `v2/m5-ceremony-rehearsal` (M2 위)
**선행**: M1(upstream gnark v0.15) + M3(비교 재정식화) + M2(Poseidon2) — 세 변경이 묶인 **단일 재-ceremony**

## 0. 목적

M1·M2·M3 은 전부 **R1CS / 해시 정체성**을 바꿨다(upstream blueprint + 비교
재정식화 + Poseidon2). 따라서 4모델 전부 **trusted setup 을 재실행**해야 published
proof 가 새 회로와 정합한다. M5 는 그 재-setup 을 **리허설**(파이프라인 검증 +
비용 측정 + 새 trust-root 기록)로 수행한다.

## 1. 리허설 ≠ 프로덕션 ceremony (중요 구분)

| | M5 리허설 (본 작업) | 프로덕션 ceremony (별도, 미수행) |
|---|---|---|
| setup | gnark `groth16.Setup` **단일자**(toxic waste = 로컬 난수) | **MPC**(다자 powers-of-tau + phase-2), toxic waste 분산 폐기 |
| 신뢰 | 없음(리허설용) — 키는 폐기 | 다자 신뢰(1명만 정직해도 안전) |
| shape | rehearsal(cap5 / 5_10) | production(예: cap50 / 50_1000), EC2 대형 박스 |
| 산출 | 파이프라인 동작·비용·회로 정체성 확정 | 배포용 `.pk`/`.vk`(공개 trust-root) |

**핵심**: gnark `Setup` 은 매 실행 난수 toxic waste 사용 → **`.vk`/`.pk` 는 실행마다
다름**(비결정적). 반면 **`.r1cs`(제약 시스템)는 회로에만 의존 → 결정적**. 그러므로:
- **회로 정체성 = `.r1cs` SHA-256**(재현 가능, "무엇을 증명하는가"의 공개 앵커).
- **검증키 = `.vk`**(ceremony 산물; 프로덕션은 MPC 의 `.vk` 가 trust-root).

리허설은 회로 정체성(r1cs)을 확정하고, vk 는 *샘플*(이 단일자 setup 의 산물)로 기록한다.

## 2. 절차 (재현)

```bash
# 4모델 재-setup (리허설 shape; DB 불요)
for p in t1 t2 t3 t4; do
  ZKPOR_BATCH_SHAPE_OVERRIDE=5_10 go run ./cmd/keygen \
    -profile profile/${p}_reference/${p}_reference.toml \
    -asset-capacity 5 -out .artifacts/m5/${p}
done
# 회로 정체성 + vk 샘플 fingerprint
shasum -a 256 .artifacts/m5/*/*.r1cs   # 결정적 = 회로 앵커
shasum -a 256 .artifacts/m5/*/*.vk     # 비결정적 = ceremony 샘플

# 전체 roundtrip (Docker+MySQL): keygen→witness→prover→verifier→userproof
bash scripts/smoke.sh profile/t4_reference/t4_reference.toml
```

> 리허설 산출물(`.pk/.vk/.r1cs`)은 `.artifacts/`(gitignore)로 폐기 대상.
> 본 문서의 fingerprint 표가 리허설 기록.

## 3. 리허설 결과 (cap5 / shape 5_10)

| 모델 | 제약수 | .r1cs SHA-256 (회로 정체성, 결정적) | .pk | .vk | Setup |
|---|--:|---|--:|--:|--:|
| t1 | 245,358 | `891887d2…d8399216` | 45.7 MB | 536 B | ~28 s |
| t2 | _(TBD)_ | _(TBD)_ | | | |
| t3 | _(TBD)_ | _(TBD)_ | | | |
| t4 | _(TBD)_ | _(TBD)_ | | | |

- **r1cs 결정성 실증**: t1 keygen 2회 → 동일 r1cs `891887d2…`(회로 안정). vk 는
  2회 상이(`fb266464…` vs `5981a616…`) = toxic-waste 비결정성 실증.
- roundtrip: `smoke.sh`(전체 서비스, Docker/MySQL) — 결과 §3.1.

## 4. 해시 정체성 / 하드코딩 상수 체크리스트 (M2 연동)

재-ceremony 는 **새 해시 정체성**(Poseidon2)을 굽는다. 회로에 하드코딩된 해시
상수는 setup 전 반드시 갱신돼 있어야 한다(`docs/M2_POSEIDON2.md §3.1`):
- `EmptyAccountLeafNodeHash`(4모델 circuit/constants.go) = `Poseidon2(0,0,0,0,0)`
  = `22f50b93…e8cacc` ✅ (M2 에서 갱신·검증).
- 그 외 하드코딩 해시 없음(전수 확인). real-witness prove 만이 불일치 검출
  (setup smoke 는 못 잡음 — M2 교훈).

## 5. 프로덕션 ceremony (미수행 — 거버넌스/인프라)

리허설이 검증하지 못하는 것 = 프로덕션 ceremony 의 범위:
1. **MPC**(다자 phase-2 contribution) — 단일자 Setup 대체. toxic-waste 분산 폐기.
2. **production shape** (cap50 / 50_1000 등) — EC2 대형 박스(`scripts/ec2`,
   `.artifacts/reports/R11D_*`), `.pk` 수~수십 GB.
3. **공개 trust-root** 배포 — production `.vk` + `.r1cs` 해시 게시.
4. 외부 audit(M6)와 연동: audit 된 회로 == ceremony 된 r1cs 동일성.

## 6. 슬라이스 / 진행
| # | 슬라이스 | 상태 |
|---|---|---|
| 1 | 플랜·runbook + t1 smoke de-risk | 진행 |
| 2 | 4모델 keygen + r1cs/vk fingerprint manifest | ☐ |
| 3 | 리포트 + HANDOFF/로드맵/메모리 | ☐ |

- 2026-06-23 — t1 keygen 동작(245,358 제약, Setup ~28s), r1cs 결정성 실증.
  smoke 하네스 fresh-checkout 버그(config dir 부재) 수정(`scripts/smoke.sh` mkdir -p).
