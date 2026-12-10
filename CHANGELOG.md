# Changelog

## [0.7.0](https://github.com/joelfernandes23/terraform-provider-kargo/compare/v0.6.0...v0.7.0) (2026-12-10)


### ⚠ BREAKING CHANGES

* Kargo 1.8 and earlier are no longer supported. The provider requires Kargo 1.9 or later.

### Features

* support complete warehouse configuration ([#35](https://github.com/joelfernandes23/terraform-provider-kargo/issues/35)) ([2da4fe4](https://github.com/joelfernandes23/terraform-provider-kargo/commit/2da4fe46cf90f67f2e95af7d5be3349452b7287d))
* support Kargo 1.10-1.12 and add kargo_promotion_task ([#39](https://github.com/joelfernandes23/terraform-provider-kargo/issues/39)) ([038b79d](https://github.com/joelfernandes23/terraform-provider-kargo/commit/038b79d0ba008a1cfe8951f8828fe389cbd254a6))


### Bug Fixes

* **deps:** update Go and dependencies with security fixes ([#40](https://github.com/joelfernandes23/terraform-provider-kargo/issues/40)) ([0026630](https://github.com/joelfernandes23/terraform-provider-kargo/commit/002663046a8f10c7df3b3db8ae284ed9e4881200))

## [0.6.0](https://github.com/joelfernandes23/terraform-provider-kargo/compare/v0.5.0...v0.6.0) (2026-09-05)


### Features

* add project config resource and data source ([#31](https://github.com/joelfernandes23/terraform-provider-kargo/issues/31)) ([94c14b8](https://github.com/joelfernandes23/terraform-provider-kargo/commit/94c14b8fd4000cf7d5285e910890a8d5b753acaf))

## [0.5.0](https://github.com/joelfernandes23/terraform-provider-kargo/compare/v0.4.1...v0.5.0) (2026-07-08)


### Features

* add kargo_stage data source ([#27](https://github.com/joelfernandes23/terraform-provider-kargo/issues/27)) ([3956595](https://github.com/joelfernandes23/terraform-provider-kargo/commit/3956595e1973f8cc6200cc2c34453f5dc22c9bd3))

## [0.4.1](https://github.com/joelfernandes23/terraform-provider-kargo/compare/v0.4.0...v0.4.1) (2026-07-05)


### Miscellaneous

* release 0.4.1 ([cda0fc8](https://github.com/joelfernandes23/terraform-provider-kargo/commit/cda0fc8ca91d79ffbbf023134660873b0c9203da))

## [0.4.0](https://github.com/joelfernandes23/terraform-provider-kargo/compare/v0.3.3...v0.4.0) (2026-07-05)


### Features

* add kargo_stage resource ([#22](https://github.com/joelfernandes23/terraform-provider-kargo/issues/22)) ([40e0495](https://github.com/joelfernandes23/terraform-provider-kargo/commit/40e04951ba3de093c93de5a56465dd51b9140405))


### Dependencies

* bump the go-minor-and-patch group with 2 updates ([#20](https://github.com/joelfernandes23/terraform-provider-kargo/issues/20)) ([99276d9](https://github.com/joelfernandes23/terraform-provider-kargo/commit/99276d9c1d32489c58c7ef8cb6f38059a88970d4))

## [0.3.3](https://github.com/joelfernandes23/terraform-provider-kargo/compare/v0.3.2...v0.3.3) (2026-05-11)


### Features

* add warehouse data source ([#17](https://github.com/joelfernandes23/terraform-provider-kargo/issues/17)) ([ee7ee82](https://github.com/joelfernandes23/terraform-provider-kargo/commit/ee7ee82dcd463f19755d575761c8ba992dfabd19))

## [0.3.2](https://github.com/joelfernandes23/terraform-provider-kargo/compare/v0.3.1...v0.3.2) (2026-04-29)


### Bug Fixes

* validate warehouse subscription repo urls ([#15](https://github.com/joelfernandes23/terraform-provider-kargo/issues/15)) ([2eec433](https://github.com/joelfernandes23/terraform-provider-kargo/commit/2eec433ac0705f06296b23fede97a71e66356a56))

## [0.3.1](https://github.com/joelfernandes23/terraform-provider-kargo/compare/v0.3.0...v0.3.1) (2026-04-28)


### Features

* Add Warehouse resource ([#13](https://github.com/joelfernandes23/terraform-provider-kargo/issues/13)) ([868bc35](https://github.com/joelfernandes23/terraform-provider-kargo/commit/868bc35782452ff073eb35300e6aa111cc782b9f))

## [0.3.0](https://github.com/joelfernandes23/terraform-provider-kargo/compare/v0.2.0...v0.3.0) (2026-04-28)


### Features

* add project data source ([#10](https://github.com/joelfernandes23/terraform-provider-kargo/issues/10)) ([1968dc2](https://github.com/joelfernandes23/terraform-provider-kargo/commit/1968dc2958d2ba2056b1d4d6942c77c6046c4f47))

## [0.2.0](https://github.com/joelfernandes23/terraform-provider-kargo/compare/v0.1.1...v0.2.0) (2026-04-18)


### ⚠ BREAKING CHANGES

* client interface, timeout, typed errors, and input validators ([#8](https://github.com/joelfernandes23/terraform-provider-kargo/issues/8))

### Features

* client interface, timeout, typed errors, and input validators ([#8](https://github.com/joelfernandes23/terraform-provider-kargo/issues/8)) ([bb53b01](https://github.com/joelfernandes23/terraform-provider-kargo/commit/bb53b01472bcd63b332d7a6108026ec338c43158))

## [0.1.1](https://github.com/joelfernandes23/terraform-provider-kargo/compare/v0.1.0...v0.1.1) (2026-04-11)


### Features

* project resource, release automation, and quality tooling ([#1](https://github.com/joelfernandes23/terraform-provider-kargo/issues/1)) ([657f145](https://github.com/joelfernandes23/terraform-provider-kargo/commit/657f145ba11221c44cdeaff73fccea77a3c3fb2a))


### Bug Fixes

* first release as v0.1.1 ([b1d22bb](https://github.com/joelfernandes23/terraform-provider-kargo/commit/b1d22bb995cda0816e9a57a44ec2896136400cd5))
* release-please creates release, GoReleaser appends assets ([d27297d](https://github.com/joelfernandes23/terraform-provider-kargo/commit/d27297d79251252718fffc44c48422d615636999))
* reset manifest to 0.0.0 — v0.1.0 was never released ([5e744b6](https://github.com/joelfernandes23/terraform-provider-kargo/commit/5e744b673e3bde655ced24bb5396a515ae8173a9))
* restore original release workflow ([a83f49f](https://github.com/joelfernandes23/terraform-provider-kargo/commit/a83f49f043a18506f9a2a23e1b1a58f77a9338ea))
* set initial-version to 0.1.0 for release-please ([9610004](https://github.com/joelfernandes23/terraform-provider-kargo/commit/9610004ca5066e978bf73f402db927c26c5f341f))
* set manifest to 0.1.0 to unblock release-please ([37b6c00](https://github.com/joelfernandes23/terraform-provider-kargo/commit/37b6c0087102553910d201a03236b40a20eeaf55))

## 0.1.0 (2026-04-11)


### Features

* project resource, release automation, and quality tooling ([#1](https://github.com/joelfernandes23/terraform-provider-kargo/issues/1)) ([657f145](https://github.com/joelfernandes23/terraform-provider-kargo/commit/657f145ba11221c44cdeaff73fccea77a3c3fb2a))


### Bug Fixes

* reset manifest to 0.0.0 — v0.1.0 was never released ([5e744b6](https://github.com/joelfernandes23/terraform-provider-kargo/commit/5e744b673e3bde655ced24bb5396a515ae8173a9))
* set initial-version to 0.1.0 for release-please ([9610004](https://github.com/joelfernandes23/terraform-provider-kargo/commit/9610004ca5066e978bf73f402db927c26c5f341f))

## 0.1.0 (2026-04-11)


### Features

* project resource, release automation, and quality tooling ([#1](https://github.com/joelfernandes23/terraform-provider-kargo/issues/1)) ([657f145](https://github.com/joelfernandes23/terraform-provider-kargo/commit/657f145ba11221c44cdeaff73fccea77a3c3fb2a))


### Bug Fixes

* set initial-version to 0.1.0 for release-please ([9610004](https://github.com/joelfernandes23/terraform-provider-kargo/commit/9610004ca5066e978bf73f402db927c26c5f341f))
