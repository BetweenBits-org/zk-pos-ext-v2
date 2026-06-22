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
> **Poseidon2-GKR 회로 최적화** + **GPU 영구 통합** = **최저 prove-COGS 의 독자 신뢰 PoR 엔진.**

근거·왜-분해불가(Poseidon 갭)·트리거는 `PRODUCTION_ROADMAP.md §3`, gate **G21**.

## Milestone chain

```
M0  de-risk spikes        ← 현재 진입점 (아직 미실행)
      A: T4 해시 비중 측정 (GKR ROI 상한)
      B: BN254 Poseidon2-GKR production-readiness (gnark PR #1407 = BLS12-377 only 였음)
  → M1  upstream gnark v0.15 base + NoOp 비교자 재구현(std/rangecheck·std/math/cmp)
  → M2  독자 Poseidon2 stack (host + in-circuit gadget)
  → M3  Poseidon2-GKR PoC (Merkle 해싱 collapse)
  → M4  GPU 영구 통합 (upstream icicle v3.2.2)
  → M5  ceremony 리허설 (4모델 재-setup)
  → M6  독자 audit
```

## Current State (2026-06-22 — v2 라인 개시 직후)

- **상태**: repo 생성 + v1 시드 push 완료. **v2-specific 작업은 0** — M0 진입 직전.
- **다음 액션 = M0 de-risk spike 2개** (위). 측정이 ROI/실현가능성을 부정하면 방향
  재고 (de-risk-first 가드레일).
- ⚠️ **seed 문서는 아직 v1-framed** — `README.md`/`PRODUCTION_ROADMAP.md` 등이
  "v1 freeze / v2 fork" 관점. v2 repo 의 자체 문서(특히 roadmap 을 *v2 개발
  로드맵*으로)는 **M1 작업**으로 재구성. 지금은 시드 그대로 둔다.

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
