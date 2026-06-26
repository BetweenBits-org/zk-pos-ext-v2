# M8 — Alpha extensibility: external module SDK + composition wiring

**시점**: 2026-06-24 (설계) → 2026-06-26 (S4·S5 landed) · **상태**: ✅ **landed — S1~S5 전부; G22 closed** (거버넌스 *실행*=분산 MPC·외부 repo 배포만 외부) · **게이트**: `PRODUCTION_ROADMAP.md §5` **G22** (closed), 하위로 **G3**(ConstraintModule API freeze)·**G16**(composition process) 닫음 · **브랜치**: `v2/m8-alpha-extensibility`
**선행**: registry 패턴(§6.2, G17, landed), R12-E 포트 역전(`pkg/*` Run importable), M7(ceremony 도구 — 조합별 키)

> 이 문서는 **설계 lock 후보**다. 코드가 landing 할 때 §6.2/§7/§8 의 architecture lock 이 본 문서 기준으로 versioned-change 된다(§9). 현재는 방향·표면·슬라이스만 확정.

## 0. 목표 / 결정

운영자(BetweenBits)가 **base 솔밴시 회로(t1~t4)를 건드리지 않고**, customer/regulator 전용 추가 제약(=alpha 회로)을 **별도 소스에서 작성·합성·주입**할 수 있게 한다.

확정된 결정(2026-06-24):

1. **신규 마일스톤 M8** — 주권(G21, COGS) 축과 직교하는 **확장성** 축. 별도 게이트 G22.
2. **외부 repo 거주 허용** — alpha 모듈은 별도 Go 모듈에 살고, **엔진을 버전-고정 의존성**으로 끌어온다. 빌드 타깃 = 외부 distribution repo, 산출 = **바이너리 1개**(코어+알파 컴파일-인).
3. **동적 로딩(.so)은 끝까지 거부** — §6.2 의 lock 유지. 회로 제약은 빌드타임 컴파일-인이어야 결정성·감사가능성이 보존된다. M8 이 확장하는 건 *모듈 거주지* 가정뿐(in-repo → 외부-repo), *로딩 방식* 아님.
4. **소유 = 단일(BetweenBits)** — 회로·키 둘 다 우리가 관리. 외부 repo 는 *신뢰 격리*가 아니라 **frozen 코어의 byte-stability·릴리스 분리**가 목적.

## 1. 현재 상태 — 무엇이 있고 무엇이 없나

이미 구현된 것(이 설계의 절반):

| 조각 | 위치 | 상태 |
|---|---|---|
| 단수 모듈 슬롯 + `SetConstraintModule` | `core/solvency/<model>/circuit/batch_create_user_circuit.go` (`module <model>spec.ConstraintModule`) | ✅ |
| per-model registry(`Register`/`NewConstraintModule`) | `core/solvency/<model>/host/constraint_registry.go` | ✅ (G17) |
| profile `[constraint].module` 스키마 | `profile/declarative/profile.go` (`Constraint.Module`) | ✅ (R7 frozen) |
| 키 이름 module 인코딩 | `BatchShape.StandardKeyName(model, module)` → `zkpor.<model>.<tier>_<users>[.<module>]` | ✅ |
| alpha **데이터** 전송층 | `core/snapshot/schema.StandardAlphaSchema` (`alpha_manifest.csv`/`alpha_values.csv`, EAV) | ✅ (§6.3-6) |
| 엔진 Run importable | `pkg/{keygen,prover,witness,verifier,userproof}` (R12-E 포트 주입) | ✅ |

**갭(이 마일스톤이 채움)**:

| 갭 | 증상 | 슬라이스 |
|---|---|---|
| **last-mile 배선 없음** | `keygenShape → NewCircuit(model, s, cap)` 가 **bare 회로**만 생성. `SetConstraintModule`/`NewConstraintModule` 호출자가 `pkg/` 에 0개. `prof.Constraint.Module` 은 **키 이름**에만 흐름. → 등록해도 회로에 안 붙음 | **S1** |
| **ComposeModules 미구현** | 단수 슬롯 → 복수(alpha+beta) 불가. 합성 코드 부재(§2.3 R5+ 계획만) | **S2** |
| **SDK 표면 미확정** | 외부 repo 가 import 할 안정 계약 미정(G3 deferred) | **S3** |
| ✅ ~~**외부 repo 컨벤션 부재**~~ | **S4 landed**: distribution main 컨벤션 + blank-import 시밍 + 레퍼런스(`examples/zkpor-alpha/`) + `docs/02 §6.2` lock 갱신 | **S4** |

## 2. 타깃 아키텍처

```
repo A (alpha 모듈)  ─┐  import: 엔진의 spec(인터페이스)+host(registry)
                      ├─ 빌드타임 ComposeModules([alpha,beta]) = 합성 모듈 1개
repo B (beta 모듈)   ─┘     │   (둘 다 같은 model 타깃 — model-typed ctx)
                            ▼
       host.NewConstraintModule(id) ──► SetConstraintModule(슬롯)  ◄── S1 배선
                            │
                            ▼
  최종 회로 = base(t1~t4) + alpha제약 + beta제약  → 바이너리 1개(distribution repo 빌드)
```

용어: alpha/beta 는 **회로가 아니라 add-only 제약 레이어(ConstraintModule)**. "두 회로 합침"이 아니라 "base 1개에 두 레이어 덧댐"이라 add-only·순서무관(§1)이 성립.

제약(§3 의 2축 모델로 정밀화):
- **model-specified 모듈은 같은 model 끼리만 합성** — 모델 고유 ctx(collateral 등)를 읽으므로 model-typed. T4-고유 alpha + T1 beta 불가. **universal 모듈은 specialize 후 cross-model 합성 가능**(§3.3). 즉 "같은 모델끼리만"은 *모델 고유 필드를 읽는* 모듈에 한정.
- **조합 = 새 회로 = 별도 ceremony** — `{A}`, `{A+B}`, `{A+B+C}` 각각 별도 `.pk/.vk`(§6, M7 도구 재사용). 런타임 모듈 교체 없음 — 빌드타임에 조합 확정.

## 3. SDK 표면 — 2축 모듈 모델 (S3 → G3 closure)

> **설계 lock (2026-06-24, 4턴 수렴)**: 모듈은 **두 독립 능력**을 가진다. 이
> 2축이 *universal · model-specified · generic-alpha* 를 좌표로 통합한다 —
> 셋은 대립이 아니라 (own-input × base-read) 평면의 점이다.

### 3.1 모듈 시그니처 — 2축

```
ConstraintModule = Define(api, own AlphaInputs, base BaseView) error
                              └─① 자기 인풋 ─┘   └─② base 읽기 ─┘
```

- **① `AlphaInputs` (generic-alpha)** — 모듈이 들고 오는 *새 입력*. **모든 모델
  동일 타입**(generic); 모듈마다 *shape*(public 스칼라 수 + per-asset/per-account/
  per-account_asset 폭)만 다르고 `NewCircuit` 시점에 sizing(base 의 `BeforeCexAssets`
  와 동일 패턴 — gnark struct 필드 = witness). 값은 alpha sidecar(`StandardAlphaSchema`,
  §6.3-6 의 snapshot/asset/account/account_asset scope)에서 projection. **param 은
  public input**(§4) → 한 (model, module, shape) ceremony 가 모든 param 값 재사용.
- **② `BaseView` — base witness read-only 핸들**. 두 구체형:
  - `UniversalBase` — 4 모델 공통 accessor(account_id, equity, debt, before/after
    totals, rangechecker). **model-agnostic**.
  - `<model>spec.Context` — 모델 고유 필드(T2~T4 collateral, T3/T4 tier ratio 등).
    **model-typed**.

### 3.2 떨어져 나오는 taxonomy

| 모듈 클래스 | ① own | ② base read | 붙는 곳 | 타이핑 |
|---|---|---|---|---|
| **pure self-contained** | ✅ | 안 읽음 | 아무 모델 | 완전 generic |
| **universal** | ✅(선택) | `UniversalBase` 만 | 아무 모델 | generic |
| **model-specified** | ✅(선택) | 모델 고유 | 그 필드를 가진 모델만 | model-typed |

generic-alpha(①)는 세 클래스에 공통으로 깔리는 축; universal/model-specified 는
② 축의 양끝. 두 축은 직교.

### 3.3 Specialize 어댑터 — universal 1회 작성 → 아무 모델 (타입안전)

```
// universal 모듈: UniversalBase 로 1회 작성
Define(api, own, base UniversalBase) error
// 각 모델 ctx 가 자신을 UniversalBase 로 노출
func (c <model>spec.Context) AsUniversal() UniversalBase
// specialize: universal → 모델-typed (generic, 1회 작성)
specialize[M](u) ⇒ <M>module { Define(api, own, ctx) { u.Define(api, own, ctx.AsUniversal()) } }
```

- universal = 1회 작성 → `specialize[T1]`/`specialize[T4]` 로 어디든.
- model-specified = 모델 ctx 직접 → 그 모델만.
- 둘 다 최종 `<model>spec.ConstraintModule` 로 귀결 → 슬롯·registry·합성 전부 기존
  메커니즘 그대로.
- Go generics vs interface+어댑터 중 어느 구현이냐는 S3 구현 결정; **어댑터 패턴이 핵심**.

### 3.4 보존 불변식 (이전 턴 결론과 정합)

| 불변식 | 통합 후 |
|---|---|
| **T4-고유 모듈 → T1 = 컴파일 불가** | 유지. `UniversalBase` 가 collateral 비노출 → T1 ctx 에 specialize 타입거부. 안전성 다운그레이드 없음 |
| **조합마다 별도 ceremony** | 유지. universal 이라도 R1CS(T1@m) ≠ R1CS(T4@m). "1회 작성"=코드 재사용이지 키 재사용 아님 |
| **add-only** | 유지. ①=새 입력(add-only), base 제약 약화 불가(§1 arch) |
| **ctx read-only** | 유지. ②=read-only view, 모듈간 값 전달 없음(§3 arch) |
| **같은 모델끼리 합성**(§2) | model-specified 는 유지; **universal 은 specialize 후 cross-model 합성 가능** |

### 3.5 안정 표면 (freeze 대상, G3)

| 심볼 | 출처 | 역할 |
|---|---|---|
| `ConstraintModule` (`ID()`, `Define(api, own, base)`) | SDK | 구현 인터페이스(2축) |
| `AlphaInputs` + shape 선언 | SDK | ① generic-alpha 컨테이너 |
| `UniversalBase` (accessor 집합) | SDK | ② model-agnostic read view |
| `<model>spec.Context` + `AsUniversal()` | spec | ② model-typed read + universal 노출 |
| `specialize[M]` 어댑터 | SDK | universal → 모델-typed |
| `<model>host.RegisterConstraintModule(id, factory)` | host | `init()` 자가등록 |
| `corespec.ConstraintModuleID` / `NoExtensionID` | core/spec | ID 타입·noop 예약 |

freeze 규약(G3): ID = `<id>.v<version>`(§6.2 G17, 외부 prefix `<exchange>.<rule>_v<v>`);
param=public input(§4); add-only(§1 arch); ctx read-only(§3 arch). 표면을 얇은
`moduleapi` 재노출로 모을지 vs 현 spec/host 위에 얹을지는 구현 결정 — 요건은
**외부 repo 가 internal/ 아닌 안정 경로 import**.

## 4. ComposeModules (S2 → G16 closure)

§2.3 의 Composite 패턴을 구현한다. 단수 슬롯 유지, 복수는 합성으로.

```go
// core/constraint_modules/composite/ (또는 per-model — model-typed 이슈는 구현 결정)
func ComposeModules(members []<M>spec.ConstraintModule) <M>spec.ConstraintModule
```

성질(§2.3-2.5):
- composite 자체가 `ConstraintModule` — uniform.
- **N=1 → identity**: `ComposeModules([m]).ID() == m.ID()` (wrapper 가 ID 안 바꿈).
- **ID = constituent ID 들 lexicographic sort + `+` join** (§2.4). 입력 순서 무관 → 같은 ceremony 키.
- **Define = sorted emit** (§2.5). R1CS bytes 결정성 → ceremony 결과 입력순서 무관.

model-typed 라 composite 도 모델별일 가능성(T4 composite 는 T4 ctx) — 제네릭 1개 vs per-model 4개는 구현 슬라이스에서 결정.

**G16 process**(§7 방향 lock 구체화): 합성 등록(=새 `.vk` ceremony) 전 **invariant 충돌 검토** 의무. 각 모듈 doc 에 assumed invariants 명시 → composite 등록 전 reviewer 가 호환성 체크(예: `business.spot_only_v1` 의 "debt 없음" 전제 vs debt-collateral assert 모듈 = unsat risk). 첫 multi-module customer 시 reviewer-who/where/fail-mode 확정.

## 5. 외부 repo distribution 패턴 (S4 → G22) — ✅ landed (2026-06-26)

**레퍼런스 = `examples/zkpor-alpha/`** (in-repo 대역; build+test 로 시밍 실증).
구성: `alphamodules/regulatorcap.go`(universal 모듈 `acme.regulator_daily_cap_v1`,
own public input + `UniversalBase` 읽기, `init()` 가 4모델 전부에 `Specialize`
자가등록) · `cmd/zkpor-keygen/main.go`(코어 `cmd/keygen` 사실상 복제 + **한 줄**
blank-import) · `profile/regulator_cap.toml` · `alphamodules/seam_test.go`. **시밍
증명**(`go test`): import → 4모델 registry 채워짐 + `NewConstraintModule` 4모델
resolve + Shape 전달 / `keygen.NewCircuit` compile-delta(base 134958 → +module
135145, **+187 제약**) / full `keygen.Run` → `.pk/.vk/.r1cs/.setup.json`(전부
module id 인코딩). **코어 파일 0 변경** → no-extension 4모델 정체성 보존.

R12-E 덕분에 `pkg/*` Run 이 이미 importable → 외부 repo 가 자기 main 작성 가능.

```
repo: zk-pos-ext (코어)            repo: zkpor-alpha (빌드 타깃)
  go.mod: 태그 배포 v0.x             go.mod: require zk-pos-ext v0.x (고정)
  pkg/keygen.Run(...) 등 노출         cmd/zkpor-keygen/main.go:
  spec/host 안정 표면(S3)               import (
                                         _ "github.com/customer/zkpor-alpha/binance"  // init 자가등록
                                         "…/pkg/keygen"; "…/core/io/vfs/osvfs"
                                       )
                                       → osvfs 포트 구성 → keygen.Run(...)
```

- blank-import 가 모듈 `init()` 실행 → registry 채움. **코어 소스 무수정.**
- 회로를 컴파일/적용하는 모든 바이너리(keygen·prover·witness·verifier·userproof·ceremony)가 같은 blank-import 필요 → distribution repo 가 그 main 들을 소유.
- §6.2 의 "새 module 추가 = engine PR + 빌드" → **"외부 repo 빌드 + 엔진 의존성"** 으로 확장(versioned). *동적 로딩 거부* lock 은 유지.

비용:
- distribution repo 가 엔진 버전 pin → 코어 bump 시 재빌드·재테스트.
- 빌드/릴리스가 2 repo 걸침(바이너리는 B 에서 산출).
- 코어 e2e 는 noop 까지만, alpha 테스트는 B.

**S4 스코프 구분**: landed 분(=메커니즘·컨벤션·레퍼런스)은 in-repo `examples/`
로 실증해 G22 *메커니즘* 을 닫는다. **실제 외부 repo 생성·원격 배포는 별도
거버넌스 단계**(S4 필수 아님) — 선결조건 둘이 남는다: ① 엔진 모듈 경로가
`github.com/BetweenBits-org/zk-pos-ext`(v1 라인)이라 v2(private `…-v2`)를
버전핀하려면 모듈경로 rename/`replace`/publish 전략 필요; ② v2 private →
빌드 측 `GOPRIVATE`+인증. (상세 = `examples/zkpor-alpha/README.md`.)

## 6. ceremony 함의 (M7 도구 재사용)

각 `(model, module-or-composite, asset_capacity, batch_shape)` tuple = 별도 trusted setup(§6.1). non-nil/non-noop 모듈은 R1CS 를 바꿔 키를 fork. `StandardKeyName` 이 이미 module 을 키에 인코딩.

- M7 의 단독/MPC 두 모드가 그대로 alpha 키에도 적용(provenance sidecar 가 (model,module) 기록).
- 후보 조합이 많을 때 **어느 조합을 미리 ceremony 해둘지** = 운영 시점 결정(§8 미lock 항목 — M8 이 닫지 않음, 거버넌스).

> **S5 (landed, `docs/M8_CEREMONY_MATRIX.md`)**: 위 ceremony 함의를 **키 거버넌스
> 매트릭스**로 확장 — 키 정체성 4축(+capacity-not-in-name·composite-set 함정),
> 네이밍·산출물, 매트릭스 폭발 경계(가능공간 vs pull-약정 셀), M7 신뢰모드 매핑,
> 사전계산 거버넌스 *프로세스*(6단계), composite invariant 훅(G16) 을 lock. 실제
> 분산 MPC *실행* 과 구체 *목록* 은 거버넌스(G21 공유 잔여).

## 7. 슬라이스 / 진행

| # | 슬라이스 | 닫는 것 | 상태 |
|---|---|---|---|
| **S1** | **last-mile 배선** — `NewConstraintModule(id)` → `SetConstraintModule` (keygen `NewCircuit`, empty ID면 set 안 함) + t2/t3 registry 대칭화 | 갭 | ✅ **landed** (`d82a029`) |
| **S2** | **ComposeModules** (Composite 구현, sort+join ID, sorted emit) | G16 | ✅ **landed** (`858e169`) |
| **S3** | **SDK 표면 — 2축 모델** (`AlphaInputs` + `BaseView{Universal\|Model}` + `specialize` 어댑터; §3) | **G3** | ✅ **landed** (`5ce9162`) |
| **S3b** | **AlphaInputs 실배선** — 회로 메커니즘 ✅ + sidecar 파서/projection ✅ + 모델별 witness 배선(S3b-2b) ✅ | — | ✅ **landed** (`7a77f03`+`d547776`+`d056677`) |
| **S3c** | **public-input verify 배선** — 프로버 self-verify(A1)·독립 verifier 재투영(A2)에 `Alpha.Public` 공급 + `Specialize.Shape` forwarding | — | ✅ **landed** (`4187c1f`) |
| **S4** | **외부 repo distribution** (distribution main 컨벤션 + blank-import seam + `docs/02 §6.2` lock 갱신 + 레퍼런스 `examples/zkpor-alpha/`) | **G22** | ✅ **landed** (2026-06-26) |
| S5 | **ceremony 매트릭스 doc** (조합별 키 governance, M7 재사용) → `docs/M8_CEREMONY_MATRIX.md` | 거버넌스 | ✅ **landed** (2026-06-26) |

의존: **S1 이 키스톤** — 단일 모듈만으로도 가치(noop→실 모듈), 없으면 S2~S4 무의미. S2/S3 는 S1 후 병렬 가능. S4 는 S3(안정 표면) 선행.

## 8. 스코프 / 잔여 / 비-목표

- **비-목표**: 동적 로딩(.so/WASM/DSL eval) — 영구 거부(§6.2). 런타임 모듈 교체 — 불가(빌드타임 확정).
- **거버넌스(M8 이 닫지 않음)**: 조합 ceremony 사전계산 전략(§8), 첫 multi-module invariant 검토 절차(G16 detail), 외부 audit 가 alpha 회로를 어떻게 다루나.
- **데이터 경로**: alpha 모듈이 입력을 필요로 하면 `StandardAlphaSchema`(§6.3-6) EAV 전송층 재사용 — 본 마일스톤은 *코드 주입* 경로(S1~S4)에 집중, 데이터 projection 은 모듈-aware connector 책임(기존 lock).

## 9. 변경 이력
- 2026-06-24 — 설계 doc 작성(doc-first). 슬라이스 S1~S5 정의, G22 신설 제안, G3·G16 하위 closure 매핑. 코드 미착수. 브랜치 `v2/m8-alpha-extensibility` 미생성.
- 2026-06-24 — §3 을 **2축 모듈 모델**로 개정(4턴 설계 수렴 lock): `Define(api, own AlphaInputs, base BaseView)`. ① generic-alpha(자기 인풋, model-agnostic, alpha sidecar projection, param=public input) × ② BaseView(`UniversalBase` agnostic / `<model>spec.Context` typed). taxonomy(self-contained/universal/model-specified) + `specialize` 어댑터(universal 1회 작성→아무 모델, 타입안전) + 보존 불변식(T4→T1 컴파일 불가·조합별 ceremony 유지). §2 합성 제약을 "모델 고유 읽는 모듈에 한정"으로 정밀화, §7 S3 갱신.
- 2026-06-24 — **S1 landed**(`d82a029`): keygen `NewCircuit(+moduleID)` 배선(empty면 b.module=nil 유지). **발견**: t2/t3 host에 registry/noop 부재(t1/t4만) → 4모델 대칭 추가. prover/witness/verifier/userproof는 keygen의 r1cs/키를 소비(회로 재compile 안 함) → S1=keygen-only로 de-scope.
- 2026-06-24 — **S3 landed**(`5ce9162`): 2축 인터페이스 4모델 적용 + `core/alpha`(AlphaInputs·UniversalBase·UniversalModule) + AsUniversal/universalView + Specialize + noop/6 mock 갱신. **r1cs-정체성 gotcha**: 회로에 `import alpha` 추가 시 소스 라인 +1 시프트 → gnark이 r1cs 디버그에 박는 라인번호 변동 → t4 no-extension 해시 변경(2바이트=`create_user_circuit.go:301`→`:302`). **회피**: 회로가 alpha를 import하지 않고 `spec.NoAlpha`(empty) 사용 → 4모델 r1cs = M2R 매니페스트 실측 일치. (manifest는 회로 소스 라인번호에 민감 — 기존 fragility.)
- 2026-06-24 — **S2 landed**(`858e169`): 4모델 host `ComposeModules([]ConstraintModule)` (Composite). ID=sorted+join("+"), N=1=identity, N=0=noop; Define=동일 sorted emit → ceremony 키 인자순서 무관. 멤버별 AlphaInputs 분배는 S3b. 테스트(sorted/order-independent/identity/empty) green. G16 *메커니즘* closure(invariant 호환성 review 절차는 첫 multi-module customer 시).
- 2026-06-24 — **S3b 회로 메커니즘 landed**(`7a77f03`): `core/alpha`에 AlphaShape/Shaped/MakeInputs + Public public-tag; 4 circuit에 `Alpha` witness 필드(+`b.Alpha`→모듈, spec.NoAlpha 제거); keygen이 Shaped 모듈이면 Alpha sizing. 데모(`core/alpha/alpha_test.go`): universal 모듈 own.Public[0]==42 → 42 satisfy/43 violate(frontend.NewWitness+cs.IsSolved, 무-신규-의존성). no-extension r1cs 4모델 불변(빈 Alpha=0 witness, t4 line-robust). **잔여 S3b-2**: 프로덕션 prover/witness가 alpha sidecar CSV(`StandardAlphaSchema` §6.3)→Alpha witness projection.
- 2026-06-24 — **S3b-2 파서/projection core landed**(`d547776`): `core/snapshot/alphasidecar` — `Parse`(manifest+values EAV, cross-invariant 강제) + `Project`(moduleID·Shape·accountIDs·nbAssets → `alpha.AlphaInputs` *big.Int 값). scope→slot(snapshot→Public/account→PerUser/asset→PerAsset), scope 내 field_name 정렬 = 결정적 순서. account_asset 미지원(슬롯 없음). 4 테스트 green. **잔여 S3b-2b**: pkg/witness가 sidecar opener를 열어 witness_runner→buildBatch→`BatchCreateUserWitness.Alpha`→serialize→`SetBatchCreateUserCircuitWitness`(.Alpha)로 Project 결과를 흘리는 모델별(4) 기계적 배선 + 등록 데모 모듈/프로파일/sidecar 픽스처로 end-to-end prove.
- 2026-06-24 — **S3b 전제: t4 디버그 cruft 제거**. "왜 t4만 라인-시프트에 r1cs가 변하나" 추적 → t4 회로에 디버그 `api.Println` 2줄이 남아 gnark이 소스 `file:line` `LogEntry`를 r1cs에 박고 있었음(t1/t2/t3=Println 0 → 본래 무감각). 제거(**제약 0개 변화**, cons/pub/sec/int 불변) → t4 매니페스트 `0653318e…`→`85cda088…` **1회 재기준화**(M2R §9.1). 라인-무감각 실증(더미 라인 추가→해시 불변). 결과: **이후 S3b struct 필드 추가가 어느 모델의 no-extension 해시도 안 바꿈** → S3의 `spec.NoAlpha` 방어트릭의 근본 원인 해소.
- 2026-06-25 — **S3b-2b 모델별 witness 배선 + e2e landed**(`d056677`): gob-safe 호스트 carrier `alpha.Values`(`*big.Int`) + `MakeValues`/`IsEmpty`/`Assign` 신설, `alphasidecar.Project`→`Values` 전환 + nil-safe `Plan{Sidecar,ModuleID,Shape}`(자기입력 있는데 sidecar 없으면 에러). 4모델: `BatchCreateUserWitness.Alpha`(gob 운반) + 회로 `SetBatchCreateUserCircuitWitness`가 `Assign()` 매핑; `witness_runner`가 `AlphaPlan`을 `buildBatch`로 스레딩해 batch별 투영(account subject=`hex(AccountID)`, asset=`0..cap-1`). `pkg/witness`가 profile 모듈 지정 시 snapshot opener에서 sidecar 파싱→모델별 Shape 해석→Plan 주입. **moduleID="" → nil Plan → no-extension 정체성 불변**(호스트 배선은 r1cs-중립). t1 e2e(`alpha_e2e_test.go`): sidecar limit=42→prove+verify, 43→IsSolved 거부, +1 제약(base 134958→134959). gob 라운드트립이 populated Alpha 보존 실증. **잔여(S3b-2b 범위 외)**: PerUser/PerAsset private 입력 회로 e2e(투영은 alphasidecar 단위테스트 커버), 단독 verifier RunBatch 통합(smoke.sh).
- 2026-06-26 — **S5 ceremony 매트릭스 doc landed** → `docs/M8_CEREMONY_MATRIX.md`. 알파가
  trusted-setup 키를 조합 폭발시키는 문제를 거버넌스 매트릭스로 lock: 키 정체성 4축(model ×
  module-or-composite × asset_capacity × batch_shape) + 함정 둘(capacity 가 `StandardKeyName`
  에 미인코딩 → 다운스트림 동일 capacity 필수; composite = 멤버집합이 정체성, 인자순서 무관) ·
  네이밍/산출물(`<stem>.{pk,vk,r1cs,setup.json}`) · 매트릭스 폭발 경계(가능공간 `2^N` vs
  pull-약정 셀 = 단일소유·deal-driven) · M7 신뢰모드 매핑(single/ceremony-rehearsal/ceremony,
  sidecar 3-mode 가 셀별 신뢰 기록) · 사전계산 거버넌스 *프로세스* 6단계(pull 트리거→셀 등록→
  리허설 게이트→composite 검토→앵커 확인→on-demand fallback) · composite invariant 훅(G16).
  **실제 분산 MPC 실행 + 구체 약정 목록 = 거버넌스(G21 공유)**. → **M8 S1~S5 전부 landed, G22 closed.**
- 2026-06-26 — **S4 외부 repo distribution landed**: 신규 트리 `examples/zkpor-alpha/`
  = 외부 distribution repo 의 in-repo 대역. `alphamodules/regulatorcap.go`(universal
  모듈 `acme.regulator_daily_cap_v1` — own `Public[0]`=per-user debt cap, `UniversalBase`
  로 `UserTotalDebt` 읽어 `debt ≤ cap` rangecheck = add-only·read-only; `init()` 가
  4모델 `host.Specialize`+`RegisterConstraintModule` 자가등록) + `cmd/zkpor-keygen/main.go`
  (코어 `cmd/keygen` 복제 + **한 줄** blank-import) + `profile/regulator_cap.toml`
  (cap5/5_10) + `alphamodules/seam_test.go`. **시밍 증명**: (always) 4모델 registry
  포함 + `NewConstraintModule` resolve + `alpha.Shaped` Shape 전달 / (always)
  `keygen.NewCircuit` compile-delta **base 134958 → +module 135145(+187)** = 프로덕션
  keygen 경로(registry→Specialize→SetConstraintModule)가 실제 회로에 합성 / (!short)
  full `keygen.Run` → `.pk/.vk/.r1cs/.setup.json` 산출(전부 module id 인코딩, mode=single).
  `docs/02 §6.2` lock 을 versioned 갱신(in-repo→외부-repo, .so 거부 유지). **코어 파일
  0 변경** → no-extension 4모델 정체성 보존(`examples/` 를 코어가 미import). **S4 스코프
  구분**: in-repo 레퍼런스로 G22 *메커니즘* closure; 실제 외부 repo 생성·원격 배포는
  별도 거버넌스(모듈경로/`GOPRIVATE` 선결 — `examples/zkpor-alpha/README.md`). **잔여 = S5**.
- 2026-06-25 — **S3c public-input verify 배선 landed**(`4187c1f`): 작성 중 발견 — `AlphaInputs.Public`은 회로 **public input**(§4 param-as-public-input)이라 prove의 self-verify와 독립 verify **모두** 값 공급 필요. enabler: `NewVerifyBatchCreateUserCircuit(commitment, alpha.Values)`(4 circuit, empty→정체성 불변). **A1**(프로버 self-verify): `DecodeAndProve`가 `witnessForCircuit.Alpha`를 내부 `groth16.Verify`에 공급 → public-input 모듈에서 **프로덕션 prove 정상**(이전엔 self-verify 실패). e2e가 `DecodeAndProve` 경로로 실증. **A2**(독립 verifier): `verifier.Options.AlphaSidecar`로 public params 재투영(snapshot-scope→배치무관, 1회) → `NewVerifyPublicWitness(commitment, alpha)`; `dispatchModuleShape`가 host registry로 Shape 해석; `cmd/verifier`가 `profile.snapshot.user_data_dir`를 `osvfs.Dir`로 래핑(새 flag 불필요). **4b**: `Specialize.Shape()` forwarding(4 host) — universal `alpha.Shaped` 모듈의 Shape가 Specialize 통과 → keygen이 universal 자기입력 모듈 sizing(이전엔 silent 유실). `TestSpecialize_*` green.
