# Changelog

## [0.2.0-alpha.1](https://github.com/substrait-io/substrait-go/compare/encoding/substraitproto/v0.2.0-alpha.0...encoding/substraitproto/v0.2.0-alpha.1) (2026-12-31)


### Bug Fixes

* **codec:** reject malformed masks in checked decoders ([#368](https://github.com/substrait-io/substrait-go/issues/368)) ([d5a2b96](https://github.com/substrait-io/substrait-go/commit/d5a2b96ea698829f3f9881a60c71f8c7415d6085))
* **encoding:** prevent panic on out-of-range AggregateRel grouping references ([#456](https://github.com/substrait-io/substrait-go/issues/456)) ([9c3732b](https://github.com/substrait-io/substrait-go/commit/9c3732b6a992a021f7668745e7e76bcac07a06b2))

## [0.2.0-alpha.0](https://github.com/substrait-io/substrait-go/compare/encoding/substraitproto/v0.1.0...encoding/substraitproto/v0.2.0-alpha.0) (2026-12-02)


### ⚠ BREAKING CHANGES

* **encoding:** The encoder now uses core /v10 types and drops legacy temporal types and removed protobuf representations. Before upgrading, use core v9 and encoder v0.1.0 to migrate persisted plans. Convert legacy temporal types and literals to precision-aware equivalents; precision 6 preserves microsecond units.

### Features

* **encoding:** migrate to core v10 and protobuf v0.109.0 ([#402](https://github.com/substrait-io/substrait-go/issues/402)) ([db85438](https://github.com/substrait-io/substrait-go/commit/db8543827f6480b0c1460172a51d41c73f4924cb))


### Bug Fixes

* **encoding:** preserve named write output mode ([#390](https://github.com/substrait-io/substrait-go/issues/390)) ([813f006](https://github.com/substrait-io/substrait-go/commit/813f0069a444d862b4e2ca3ebf9efee4187a3ab2)), closes [#361](https://github.com/substrait-io/substrait-go/issues/361)
* **encoding:** sort type variation and function declarations by anchor ([#385](https://github.com/substrait-io/substrait-go/issues/385)) ([16039c0](https://github.com/substrait-io/substrait-go/commit/16039c0123b9ea26b081d94185f8bb233f9d1100))

## 0.1.0 (2026-11-03)


### Bug Fixes

* **encoding:** always write both compound interval components ([#376](https://github.com/substrait-io/substrait-go/issues/376)) ([4ffbe38](https://github.com/substrait-io/substrait-go/commit/4ffbe38d34b91e758925913f3e75160a0f96ae5d))
