# M2 — Sovereign Poseidon2 Stack (host + in-circuit)

**시점**: 2026-06-23 · **게이트**: `PRODUCTION_ROADMAP.md §3` G21, M2 · **브랜치**: `v2/m2-poseidon2-stack` (M3 위)
**선행**: M0 spike B(BN254 Poseidon2 ready in gnark v0.15), M1(원조 Poseidon vendor), M3(비교 재정식화)

## 0. 목표 / 결정

엔진의 해시를 **원조 Poseidon → Poseidon2 over BN254** 로 교체한다. account leaf·
SMT 노드·batch commitment·assetId 해시 전부 Poseidon2 가 된다. = **의도적 해시
정체성 변경** → 재-ceremony(M5) + 재-audit(M6) 가 흡수.

- **구현 베이스 = upstream**(M1 동기와 정합): circuit = gnark v0.15 `std/hash/poseidon2`,
  host = gnark-crypto v0.20 `ecc/bn254/fr/poseidon2`. M1 처럼 vendoring 하지 않는다 —
  upstream 이 유지·audit 하는 paired 라이브러리이고, host↔circuit 일치가 보장됨.
  "독자(sovereign)"는 *엔진이 해시 선택·ceremony·audit 를 소유*한다는 의미이지
  해시 코드를 fork 한다는 의미가 아니다(스택은 upstream, 신뢰는 독자).
- **구성**: Merkle-Damgard, default params **width 2 / rf 6 / rp 50**, 초기 상태 **0**.
  host `poseidon2.NewMerkleDamgardHasher()` ↔ circuit `poseidon2.New(api)` 가
  **정확히 같은 구성**(둘 다 MD + 동일 permutation + init 0).

## 1. De-risk gate (통과 ✅, 2026-06-23)

**host Poseidon2 digest == circuit Poseidon2 digest** 를 실측 검증.
`TestPoseidon2HostMatchesCircuit`(`core/circuit/poseidon2spike_test.go`):
host `NewMerkleDamgardHasher().Write(e.Marshal())×n .Sum()` == circuit
`New(api).Write(v...).Sum()`. 예: P2-MD(1,2) = 4443…2364, circuit Solve 통과.

→ host-계산 witness 가 circuit 을 만족함이 보장 → M2 는 "permutation 교체 +
API 보존" 작업으로 안전하게 환원.

## 2. 구현 전략 — API 보존 내부 교체

call site(host 51 + circuit 24)를 건드리지 않도록 **공개 API 유지**, 내부만 교체:

| 패키지 | 공개 API (유지) | 내부 (M1 원조 → M2) |
|---|---|---|
| `core/poseidon` (host) | `Poseidon(...*fr.Element) *fr.Element`, `PoseidonBytes(...[]byte) []byte`, `NewPoseidon() hash.Hash`, `BlockSize` | 원조 permutation+constants → `poseidon2.NewMerkleDamgardHasher()` (Write each `e.Marshal()`, Sum) |
| `core/circuit/poseidon` (circuit) | `Poseidon(api, ...Variable) Variable` | 원조 gadget+constants → `poseidon2.New(api)` (Write inputs, Sum) |

- 원조 Poseidon `constants.go`(host 946KB) / `constants/`(circuit 13파일) **삭제**.
- `digest`(Write modulus-check, Sum-flush) 등 host wrapper 의미는 **보존**
  (PoseidonBytes 경유 → Poseidon2). merkle 재사용 패턴 불변.
- **KAT 갱신**: M1 의 원조-Poseidon KAT 벡터는 **의도적으로 변경**됨 → Poseidon2
  벡터로 재freeze(host + host==circuit). 이게 M5 ceremony 가 묶을 새 해시 정체성.

## 3. 슬라이스
| # | 슬라이스 | 검증 | 상태 |
|---|---|---|---|
| 1 | 본 문서 + de-risk gate | spike PASS | ✅ |
| 2 | host+circuit 내부 Poseidon2 교체 + 원조 constants 삭제 + KAT 재freeze | build/vet/test; host==circuit | ☐ |
| 3 | 4모델 e2e(새 해시로 일관 prove/verify) + 문서 | e2e green | ☐ |

## 4. 잔여 / ceremony
- 해시 정체성 변경 = **재-ceremony(M5)**. M2 는 키 재생성 안 함; setup_test 는 새 회로로 통과만 확인.
- M1·M2·M3 모두 단일 M5 재-ceremony 로 묶임(roadmap §3 번들링).
- Poseidon2 의 audit 적정성은 M6 외부 audit 에서 upstream 파라미터와 함께 검토.

## 5. 진행 로그
- 2026-06-23 — 슬라이스 1: de-risk gate 통과(host==circuit). 브랜치 `v2/m2-poseidon2-stack`.
