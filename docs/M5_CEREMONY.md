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

## 3. 리허설 결과 (cap5 / shape 5_10, 2026-06-23)

**회로 정체성 = `.r1cs` SHA-256** (결정적; 새 sovereign 스택의 "무엇을 증명하는가" 앵커):

| 모델 | .r1cs SHA-256 (회로 정체성) | r1cs / pk / vk | Setup | roundtrip |
|---|---|--:|--:|:--:|
| t1_simple_margin | `891887d2c5e6b8ec…cd8399216` | 25.4 / 43.6 MB / 536 B | ~28 s | ✅ |
| t2_static_haircut_margin | `c90a47227f048258…9ec465b94` | 26.1 / 44.6 MB / 536 B | 19.8 s | ✅ |
| t3_tiered_haircut_margin_1pool | `3adee6152b4a6c01…8c4223d4` | 27.7 / 56.0 MB / 536 B | 23.6 s | ✅ |
| t4_tiered_haircut_margin_3pool | `a41629c03210a9e7…04a22c61` | 32.0 / 64.2 MB / 536 B | 26.2 s | ✅ |

- **r1cs 결정성 실증**: t1 keygen 2회 → 동일 r1cs `891887d2…`(회로 안정/재현). vk 는
  2회 상이(`fb266464…` vs `5981a616…`) = toxic-waste 비결정성 실증 → **production trust-root
  은 MPC `.vk` 여야 함**(단일자 Setup 의 vk 는 폐기).
- **roundtrip(전체 4모델 ✅)**: `smoke.sh`(keygen→witness→prover[groth16.Prove+Verify]→
  verifier[batch chain check: "All proofs verify passed"]→userproof→verifier -user
  ["verify pass"]), Docker/MySQL, cap5/5_10. 새 Poseidon2 해시 정체성으로 일관 동작.

### 3.1 리허설이 잡은 결함 (full-smoke 의 가치)
in-memory e2e(M2)는 통과했지만 **full smoke 가 2건의 해시 정체성 회귀를 검출**:
1. `pkg/verifier.emptyAccountTreeRootHex` 원조값 stale → verifier **chain check** 실패
   (`account tree root not match`). e2e 는 verifier 비즈니스로직 미실행 → smoke 만 검출.
   Poseidon2 값 `195bfc9abc…` 로 수정.
2. smoke 하네스 fresh-checkout 버그(config dir 부재) → `mkdir -p` 수정.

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
| 1 | 플랜·runbook + t1 smoke de-risk + 해시상수/하네스 수정 | ✅ |
| 2 | 4모델 재-setup + full roundtrip + r1cs 정체성 manifest | ✅ |
| 3 | 리포트 + HANDOFF/로드맵/메모리 | 진행 |

- 2026-06-23 — **4모델 전부 재-setup + full smoke roundtrip green** (새 sovereign
  스택 M1+M2+M3). r1cs 결정성 실증, vk 비결정성(MPC 필요) 실증. full smoke 가 검출한
  2건(verifier empty-tree-root, 하네스 config dir) 수정. r1cs 정체성 manifest §3.
  **잔여 = 프로덕션 MPC ceremony §5**(별도 거버넌스/인프라).
