### Added

- Add `Env.HasSecureRandom`, false only in a mini program or mini game on a host without a secure random source, such as Douyin mini games, whose API documents none, where `crypto/rand` is seeded from weak entropy (#3061).

### Security

- Seed `crypto/rand` in mini programs from the host's secure `getRandomValues` into ChaCha20 instead of serving `Math.random`, falling back to weak entropy, with `Env.HasSecureRandom` false, on Alipay, in Douyin's sandbox and on a Douyin base library before 2.87.0 (#3061).
