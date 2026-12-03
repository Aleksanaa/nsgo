### Breaking

- Stop starting mini programs on hosts without a secure random source rather than serve `crypto/rand` from `Math.random` (#3061): Alipay documents no such source, so Alipay mini programs do not start until NSGo seeds them another way.

### Security

- Seed `crypto/rand` in mini programs from the host's secure `getRandomValues` and serve it from ChaCha20 instead of `Math.random` (#3061).
