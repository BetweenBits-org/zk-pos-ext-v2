# M8 S5 — Alpha ceremony 매트릭스 (키 거버넌스)

**시점**: 2026-06-26 · **게이트**: `PRODUCTION_ROADMAP.md §5` **G22** (M8 마지막 슬라이스) · **브랜치**: `v2/m8-alpha-extensibility`
**선행**: M5(회로정체성 manifest), M2R(manifest 갱신 §9.1), M7(두-모드 trusted setup 도구 `docs/M7_CEREMONY_TOOLING.md`), M8 S1~S4(`docs/M8_ALPHA_EXTENSIBILITY.md`)

> 이 문서는 **거버넌스 프레임 lock**이다. 알파 확장성이 trusted-setup 키를
> 조합 폭발시키므로, **어떤 (model × module × capacity × shape) 키가 존재하며
> 어느 것을 언제·어떤 신뢰모드로 굽나**의 *프로세스*를 고정한다. 구체적
> 사전계산 *목록*과 실제 production MPC *실행*은 lock 하지 않는다(§7).

## 0. S5 가 닫는 것 / 안 닫는 것

| | |
|---|---|
| ✅ **닫음** | 키 정체성 튜플 정의(§1) · 네이밍·산출물 규약(§2) · 매트릭스 구조와 폭발 경계(§3) · 신뢰모드 매핑(M7 재사용, §4) · 사전계산 거버넌스 *프로세스*(§5) · composite invariant 검토 훅(§6, G16 연동) |
| ❌ **안 닫음(거버넌스)** | 구체적 고객 조합 목록(첫 알파 고객 확정 시) · 실제 production 분산 MPC ceremony 실행(G21/M7 §5 와 공유 잔여) · 어느 셀을 사전계산 vs on-demand 할지의 운영 결정(§7) |

S5 는 **doc 슬라이스**다(코드 없음). M8 의 코드는 S1~S4 로 완결되었고, 남은 건
"이 메커니즘이 만들 키들을 운영상 어떻게 관리하나"라는 거버넌스 문서뿐이다.

## 1. 키 정체성 튜플 — 4축

하나의 trusted setup = 하나의 `{.pk, .vk, .r1cs, .setup.json}` = **아래 4축의 한 점**.
non-noop 모듈은 R1CS 를 바꿔 키를 fork 한다(추가 제약 = 다른 회로 = 다른 키).

| 축 | 의미 | 키 이름 인코딩? | 출처 |
|---|---|---|---|
| **model** | t1~t4 솔밴시 모델 | ✅ | `profile.model` |
| **module-or-composite** | `""`(noop) / 단일 alpha id / composite id | ✅ | `profile.[constraint].module` |
| **asset_capacity** | 유저당 최대 비-빈 자산 슬롯(witness 폭) | ❌ **이름에 없음** | `profile.asset_capacity` |
| **batch_shape** | `(asset_count_tier, users_per_batch)` | ✅ | `profile.[[batch_shapes]]` |

### 함정 1 — capacity 는 키 이름에 없다
`StandardKeyName` 은 capacity 를 인코딩하지 **않는다**(`core/spec/batch_shape.go`,
`pkg/keygen` 주석). 같은 stem 이라도 capacity 가 다르면 **witness shape 가
달라 prove/verify 가 깨진다.** → 다운스트림(prover/witness/verifier)은 keygen 과
**동일 capacity** 로 구성해야 한다. 매트릭스의 각 행은 capacity 를 **명시 컬럼**으로
들고 가야 한다(이름만으로는 식별 불가).

### 함정 2 — composite 는 인자순서 무관, 멤버집합이 정체성
composite id = 멤버 id 들 **lexicographic sort + `+` join**(S2). `A+B` 와 `B+A`
는 **같은 키**다(같은 R1CS, sorted emit). 매트릭스는 *멤버 집합*으로 행을 센다.

## 2. 네이밍 + 산출물

```
stem  = zkpor.<model>.<assetTier>_<usersPerBatch>[.<module-or-composite>]
files = <stem>.pk  <stem>.vk  <stem>.r1cs  <stem>.setup.json
```

- 예(base, noop): `zkpor.t1_simple_margin.50_1000`
- 예(alpha): `zkpor.t1_simple_margin.5_10.acme.regulator_daily_cap_v1`
- 예(composite): `zkpor.t4_tiered_haircut_margin_3pool.50_700.acme.foo_v1+bar.baz_v2`

각 키의 **`.setup.json`(provenance sidecar)** 이 그 셀의 신뢰모델 + 회로앵커를
담는다(§4). `r1cs_sha256` = `.r1cs` 의 SHA-256 = **M5/M2R 정체성 manifest 해시**
→ "감사한 회로 == 키가 가리키는 회로" 사슬을 닫는다.

## 3. 매트릭스 구조 — 왜 폭발하나

```
키 수 ≈ Σ_model  |배포된 module-set(noop + 단일 + composite)|
              × |capacities(model)|
              × |shapes(model)|
```

- **base(noop)** 는 모델당 `capacities × shapes` — 유한·관리 가능(M5/M2R 가 이미 manifest).
- **alpha** 가 `module-set` 차원을 추가 → 모듈 N개면 배포 가능한 부분집합(단일+composite)이
  최대 `2^N` → **전부 사전 ceremony 불가**. 따라서 *어느 조합을 미리 굽나* 가 운영 판단(§5).
- 단, **단일 소유 모델**(BetweenBits 가 회로·키 관리, M8 §0 결정 #4)이라 실제
  배포 조합은 고객 계약이 정의하는 **소수**다 — 폭발은 *가능 공간*이고 *실제 셀*은
  계약 주도(pull). 매트릭스는 가능 공간이 아니라 **약정된 셀의 living register** 다.

### 정체성 앵커 (현재 base manifest)
no-extension 4모델 r1cs(=M2R §9.1, t4 는 본 브랜치 §S3b 에서 Println cruft 제거 후
재기준): t1 `218b11bb…` · t4 `85cda088…` (전체 4모델 = `docs/M2R_POSEIDON2_ARITY.md §9.1`).
alpha 셀의 앵커는 그 키의 `.setup.json.r1cs_sha256` 가 정의(예: 위 reference
`…regulator_daily_cap_v1` @ cap5/5_10 = `80393076…`, mode=single — `examples/zkpor-alpha` 실측).

## 4. 신뢰모드 매핑 — M7 두-모드 재사용

각 셀(키)은 M7 의 setup 모드 중 하나로 구워지고, `.setup.json.mode` 에 기록된다
(`core/setupmeta`). **prover/verifier 무변경** — 모드는 *키를 어떻게 구웠나* 한 곳만
다르다(R1CS·정체성 동일).

| mode | 도구 | 신뢰 | 매트릭스 용도 |
|---|---|---|---|
| `single` | `pkg/keygen` (`cmd/keygen`, `cmd/zkpor-keygen`) | 운영자가 toxic waste 폐기했다고 신뢰 | dev/staging·smoke·벤더신뢰 수용 셀 |
| `ceremony-rehearsal` | `pkg/ceremony` (in-process 다자 시뮬) | 도구 검증용, **프로덕션 신뢰 아님** | 프로덕션 셀의 리허설 |
| `ceremony` | `pkg/ceremony` (분산, 공개 beacon) | **1-of-N**(1명만 정직하면 안전) | **프로덕션 신뢰근 셀** |

규칙(lock):
- **프로덕션 약정 셀**(고객이 신뢰민감) → `ceremony`. 리허설로 도구 검증 후 분산 실행.
- **dev/smoke 셀** → `single` 로 충분.
- 모든 셀은 sidecar 의 3-mode 로 **단일머신 리허설 키를 프로덕션 신뢰로 오인**하는
  사고를 차단(M7 §3). 매트릭스 행 = 그 sidecar 와 1:1.

## 5. 사전계산 거버넌스 *프로세스* (lock)

폭발(§3) 때문에 "무엇을 미리 굽나"는 결정이 필요하다. S5 는 그 **프로세스**를 고정한다
(구체 *목록* 은 운영 산물):

1. **트리거 = pull** — 새 셀은 *고객/규제 약정이 당길 때* 추가(M8 §0: deal-driven,
   투기적 사전생산 금지 = v1 freeze 정책의 확장).
2. **셀 등록** — 약정 시 매트릭스에 행 추가: `(model, capacity, shape(s), module-set,
   목표 mode, 상태)`. 상태 = `planned → rehearsed → ceremony-sealed → live`.
3. **리허설 게이트** — 프로덕션 ceremony 전 반드시 `ceremony-rehearsal` 로 도구·shape
   검증(own-Phase1 느림 → PoT 재사용 필요 여부 판정, M7 §5).
4. **composite 검토 훅** — module-set 이 ≥2 면 §6 invariant 호환성 검토 통과가 ceremony 선행조건.
5. **앵커 확인** — ceremony 산출 `.setup.json.r1cs_sha256` 가 그 셀의 회로앵커(base=manifest;
   alpha=keygen 실측)와 일치하는지 검증 → "감사 회로 == 키 회로" 닫힘.
6. **on-demand fallback** — 약정 안 된 조합은 사전생산하지 않음; 필요 시 그 시점 ceremony.

## 6. composite invariant 호환성 훅 (G16 process 연동)

복수 모듈 합성(composite) 셀은 ceremony 전 **invariant 충돌 검토** 의무(M8 §4 G16 process).
각 모듈 doc 의 assumed invariants 를 reviewer 가 대조 — 예: "debt 없음" 전제 모듈 +
debt-collateral assert 모듈 = unsat risk. 이 검토 통과가 §5-4 의 ceremony 선행조건.
reviewer-who/where/fail-mode 의 구체화는 첫 multi-module customer 시(거버넌스).

## 7. 잔여 (M8 이 닫지 않음 = 거버넌스)

- **실제 production 분산 MPC ceremony 실행** — 독립 참여자·공개 beacon·transcript·attestation.
  M7 §5 잔여(2)와 **동일** — G21 의 프로덕션 ceremony 거버넌스와 공유. 도구(M7)·프레임(본 문서)은
  준비됨; *수행* 이 거버넌스.
- **PoT(Perpetual Powers-of-Tau) 재사용** — own-Phase1 회피(M7 §5 잔여(1), 엔진 작업).
- **구체적 약정 셀 목록** — 첫 알파 고객 확정 시 채워지는 living register.

## 8. 예시 매트릭스 (형식 — 약정 시 채움)

| model | capacity | shape | module-set | target mode | 상태 | 앵커(r1cs_sha) |
|---|---|---|---|---|---|---|
| t1_simple_margin | 50 | 50_1000 | `""`(noop) | ceremony | live(M2R) | `218b11bb…` (manifest) |
| t4_…3pool | 50 | 50_700 | `""`(noop) | ceremony | live(M2R) | `85cda088…` (manifest) |
| t1_simple_margin | 5 | 5_10 | `acme.regulator_daily_cap_v1` | single(ref) | rehearsed | `80393076…` (실측) |
| *(약정 시 추가)* | … | … | `…+…`(composite) | ceremony | planned | *(ceremony 산출)* |

## 9. References
- `docs/M7_CEREMONY_TOOLING.md` — 두-모드 도구(single/MPC), provenance sidecar.
- `docs/M5_CEREMONY.md`, `docs/M2R_POSEIDON2_ARITY.md §9.1` — base 회로정체성 manifest.
- `docs/M8_ALPHA_EXTENSIBILITY.md` — §3(SDK)·§4(ComposeModules/G16)·§5(distribution)·§6(ceremony 함의).
- `core/setupmeta` — `Provenance` sidecar(mode·r1cs_sha256). `core/spec/batch_shape.go` — `StandardKeyName`.
- `examples/zkpor-alpha/` — alpha 키 reference(stem·sidecar 실측).

## 10. 변경 이력
- 2026-06-26 — **S5 landed** (doc). 키 정체성 4축 + capacity-not-in-name·composite-set 함정,
  네이밍·산출물, 매트릭스 폭발 경계(가능공간 vs 약정 셀), M7 신뢰모드 매핑, 사전계산 거버넌스
  프로세스(pull-driven·6단계), composite invariant 훅(G16), 잔여(분산 MPC 실행=G21 공유·PoT·목록).
  → **M8 슬라이스 S1~S5 전부 landed; G22 closed**(거버넌스 실행만 외부).
