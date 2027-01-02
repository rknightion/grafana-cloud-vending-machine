# Changelog

## [5.0.6](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v5.0.5...v5.0.6) (2027-01-02)


### Miscellaneous Chores

* **ci:** retire the trigger-docs-sync workflow ([#615](https://github.com/rknightion/grafana-cloud-vending-machine/issues/615)) ([efdfef7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/efdfef718ba5c08db030e6db39de6f2b6d60950b))
* **deps:** update rknightion/.github action to v1.71.0 ([#605](https://github.com/rknightion/grafana-cloud-vending-machine/issues/605)) ([9f8ec7c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9f8ec7cfb39c7f7d135a31bf34da474a623e2e80))
* **deps:** update rknightion/.github action to v1.72.0 ([#606](https://github.com/rknightion/grafana-cloud-vending-machine/issues/606)) ([c58acc0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c58acc06798dd65442593457ea1f1e5c07861f9b))
* **deps:** update rknightion/.github action to v1.72.1 ([#612](https://github.com/rknightion/grafana-cloud-vending-machine/issues/612)) ([10532e4](https://github.com/rknightion/grafana-cloud-vending-machine/commit/10532e4e2bd462cb9577a4cb01f091f70f4a70e5))
* **vended:** sync from rknightion/.github main ([#613](https://github.com/rknightion/grafana-cloud-vending-machine/issues/613)) ([bca6350](https://github.com/rknightion/grafana-cloud-vending-machine/commit/bca6350dd49a0acb70504ce9b1a182eda21b5208))
* **vended:** sync from rknightion/.github main ([#617](https://github.com/rknightion/grafana-cloud-vending-machine/issues/617)) ([014fafc](https://github.com/rknightion/grafana-cloud-vending-machine/commit/014fafcaaa97252cb7565b936f3c62fdee0b9446))

## [5.0.5](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v5.0.4...v5.0.5) (2026-12-30)


### Documentation

* refresh documentation for changes since c883e80ae7d0 ([#602](https://github.com/rknightion/grafana-cloud-vending-machine/issues/602)) ([d96cc78](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d96cc780425c4299b3fd8afffed08242cbb3173b))

## [5.0.4](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v5.0.3...v5.0.4) (2026-12-30)


### Bug Fixes

* pin the signed vending function with pending lookup handling ([#601](https://github.com/rknightion/grafana-cloud-vending-machine/issues/601)) ([272cc25](https://github.com/rknightion/grafana-cloud-vending-machine/commit/272cc2594e543b58f8c4b507fba26ea0e301b422))
* use consistent history traversal in release checks ([#598](https://github.com/rknightion/grafana-cloud-vending-machine/issues/598)) ([c883e80](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c883e80ae7d0eca992ec3dc913876f0740051d69))
* wait for pending resource lookups before evaluating readiness ([#599](https://github.com/rknightion/grafana-cloud-vending-machine/issues/599)) ([190597f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/190597f6cffb561fc8a44ea22ac4c6de15f05627))


### Documentation

* refresh documentation for changes since 1a486e5b234d ([#593](https://github.com/rknightion/grafana-cloud-vending-machine/issues/593)) ([5705df9](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5705df985d77baaa58227b767d92018cafca1826))


### Miscellaneous Chores

* **deps:** update rknightion/.github action to v1.70.1 ([#595](https://github.com/rknightion/grafana-cloud-vending-machine/issues/595)) ([0f7a40b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0f7a40bd27b46db51d56d68ae56247727cf5a16e))

## [5.0.3](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v5.0.2...v5.0.3) (2026-12-29)


### Bug Fixes

* **deps:** update module go.yaml.in/yaml/v3 to v4 ([#585](https://github.com/rknightion/grafana-cloud-vending-machine/issues/585)) ([74417ea](https://github.com/rknightion/grafana-cloud-vending-machine/commit/74417ea4e698d00ed59ab6df5391daa5ec0b8c76))
* **docs:** wait for Crossplane packages before applying AWS ([#579](https://github.com/rknightion/grafana-cloud-vending-machine/issues/579)) ([5746513](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5746513b9934051ec9a3f840c1b47f719bf5d2a1))
* install the signed function package from the current runtime sources ([#592](https://github.com/rknightion/grafana-cloud-vending-machine/issues/592)) ([a8855af](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a8855afb212dd01e7cd2209c221ef50740dea077))
* keep the Golden SLO composition input outside the installable catalogue ([#588](https://github.com/rknightion/grafana-cloud-vending-machine/issues/588)) ([8a86dea](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8a86dead2ef82258fe9d2f18d891e1805cfb8a1f))
* pass organisation settings to k6 and recognise provider resources by kind ([#576](https://github.com/rknightion/grafana-cloud-vending-machine/issues/576)) ([94399aa](https://github.com/rknightion/grafana-cloud-vending-machine/commit/94399aae58852902d2a42e4906f163a6b3606c59))
* render unbraced matchers in shipped fleet profiles ([#578](https://github.com/rknightion/grafana-cloud-vending-machine/issues/578)) ([d11fe55](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d11fe55146e2d6b611d0b7d774334c73f51b79ba))
* replace the function package used by v5.0.0 to v5.0.2 ([#575](https://github.com/rknightion/grafana-cloud-vending-machine/issues/575)) ([6bd8ced](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6bd8ced89251b30b97f74889c260393a710e029f))
* report unhealthy Crossplane packages and revisions as degraded ([#580](https://github.com/rknightion/grafana-cloud-vending-machine/issues/580)) ([4276987](https://github.com/rknightion/grafana-cloud-vending-machine/commit/42769875f2bad5a73528b0ce7458f64b1686d5ef))


### Performance Improvements

* skip runtime checks on unrelated changes and deduplicate history scans ([#581](https://github.com/rknightion/grafana-cloud-vending-machine/issues/581)) ([e26eaf4](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e26eaf451d02df812e07786cccba10dd1ce394b5))


### Documentation

* refresh documentation for changes since c07b7866e901 ([#591](https://github.com/rknightion/grafana-cloud-vending-machine/issues/591)) ([1a486e5](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1a486e5b234dd2b2d00fc569d1f3b27d76dc7f1d))
* refresh documentation for changes since v5.0.2 ([#584](https://github.com/rknightion/grafana-cloud-vending-machine/issues/584)) ([c07b786](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c07b7866e9015eda2c53ded616545f22a2820257))


### Miscellaneous Chores

* **deps:** update peter-evans/repository-dispatch action to v4.0.2 ([#577](https://github.com/rknightion/grafana-cloud-vending-machine/issues/577)) ([3e0063c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3e0063c590e2f1671eb75a297147bbb0dd3b8045))
* **deps:** update rknightion/.github action to v1.69.10 ([#559](https://github.com/rknightion/grafana-cloud-vending-machine/issues/559)) ([0d209e9](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0d209e988c42709d9766a662f4825271615796b6))
* **deps:** update rknightion/.github action to v1.69.11 ([#560](https://github.com/rknightion/grafana-cloud-vending-machine/issues/560)) ([8609220](https://github.com/rknightion/grafana-cloud-vending-machine/commit/860922054265e975920fffa639cfb5f70c0015f1))
* **deps:** update rknightion/.github action to v1.69.12 ([#563](https://github.com/rknightion/grafana-cloud-vending-machine/issues/563)) ([cf431a2](https://github.com/rknightion/grafana-cloud-vending-machine/commit/cf431a27f256e3fb6e11304cb3d1ba22d43d2cde))
* **deps:** update rknightion/.github action to v1.69.13 ([#567](https://github.com/rknightion/grafana-cloud-vending-machine/issues/567)) ([86e4108](https://github.com/rknightion/grafana-cloud-vending-machine/commit/86e41087ecbbd06f76da0baaec1c15b75c30e0c8))
* **deps:** update rknightion/.github action to v1.70.0 ([#589](https://github.com/rknightion/grafana-cloud-vending-machine/issues/589)) ([8bcb3b8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8bcb3b8227d43d0859be527c8d15613fac1a1b98))
* **vended:** sync from rknightion/.github main ([#561](https://github.com/rknightion/grafana-cloud-vending-machine/issues/561)) ([ea269db](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ea269db65f972549ce21113b028e2627074fa788))
* **vended:** sync from rknightion/.github main ([#574](https://github.com/rknightion/grafana-cloud-vending-machine/issues/574)) ([d5b175f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d5b175f2011ed24be5db8c45af74fd238d32a638))
* **vended:** sync from rknightion/.github main ([#587](https://github.com/rknightion/grafana-cloud-vending-machine/issues/587)) ([4b2f395](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4b2f3957f61d8b8eb9bd44528081f97d10331d8d))

## [5.0.2](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v5.0.1...v5.0.2) (2026-12-27)


### Documentation

* clarify the stack provisioning entry point ([#556](https://github.com/rknightion/grafana-cloud-vending-machine/issues/556)) ([b6612f0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b6612f0d6585a28573f938eb83eaee3378d2da84))


### Miscellaneous Chores

* **deps:** update rknightion/.github action to v1.69.7 ([#554](https://github.com/rknightion/grafana-cloud-vending-machine/issues/554)) ([3786608](https://github.com/rknightion/grafana-cloud-vending-machine/commit/37866082dbff378c6c578d758ef8a0c357aa42ef))
* **deps:** update rknightion/.github action to v1.69.8 ([#555](https://github.com/rknightion/grafana-cloud-vending-machine/issues/555)) ([9bdef56](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9bdef56f4325405dcd8704b52b2f89f35a410eda))

## [5.0.1](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v5.0.0...v5.0.1) (2026-12-27)


### Miscellaneous Chores

* **vended:** sync from rknightion/.github main ([#550](https://github.com/rknightion/grafana-cloud-vending-machine/issues/550)) ([06ac558](https://github.com/rknightion/grafana-cloud-vending-machine/commit/06ac5585af48f5ba834288a28a4ec205cdaedfa0))

## [5.0.0](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v4.0.0...v5.0.0) (2026-12-26)


### ⚠ BREAKING CHANGES

* require approved datasource URLs and resolve custom role profiles ([#515](https://github.com/rknightion/grafana-cloud-vending-machine/issues/515))

### Features

* surface stack wait reasons and managed resource status ([#524](https://github.com/rknightion/grafana-cloud-vending-machine/issues/524)) ([abd47c8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/abd47c8519d2854362da07b2bebde3091f43db17))


### Bug Fixes

* align admission policy configuration with custom API groups ([#519](https://github.com/rknightion/grafana-cloud-vending-machine/issues/519)) ([4b6ac82](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4b6ac8253f748142cd3668466b4661c0aaae57d6))
* align catalogue examples and joined resource identities ([#525](https://github.com/rknightion/grafana-cloud-vending-machine/issues/525)) ([6f9745e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6f9745e24d19b9d3f46bfeedb8818b18ab878f6a))
* require approved datasource URLs and resolve custom role profiles ([#515](https://github.com/rknightion/grafana-cloud-vending-machine/issues/515)) ([e8a72bf](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e8a72bfa89e82adf2322fc692d42646d526f347f))
* **test:** make source-discovery tests work under Go -trimpath ([#540](https://github.com/rknightion/grafana-cloud-vending-machine/issues/540)) ([9e0a787](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9e0a7879c05a5949af1f14e0634724146ccfea9b))


### Performance Improvements

* **function:** index inventory declarations per reconcile to eliminate quadratic scaling ([#542](https://github.com/rknightion/grafana-cloud-vending-machine/issues/542)) ([7c7068c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7c7068c8c62023fd3cc99eb4c5a579c5037baa63))


### Documentation

* give every page a kind and a reader, and check the docs in CI ([#504](https://github.com/rknightion/grafana-cloud-vending-machine/issues/504)) ([c2cc14b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c2cc14ba5c9f5284e4d43166aa9c8ca003894123))
* keep each runbook and section in one place ([#507](https://github.com/rknightion/grafana-cloud-vending-machine/issues/507)) ([7d62f22](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7d62f226520a1bc23549e79337293d9fa96b74d0))
* refresh documentation for changes since f94671b36f04 ([#544](https://github.com/rknightion/grafana-cloud-vending-machine/issues/544)) ([dec3d4c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/dec3d4ce2ed71b7b8eae76c545fc337744be3f8a))
* refresh documentation for changes since v4.0.0 ([#529](https://github.com/rknightion/grafana-cloud-vending-machine/issues/529)) ([f94671b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f94671b36f048beb7691e6c0c8349f5bf2c0d981))


### Miscellaneous Chores

* **deps:** update dependency @informalsystems/quint to v0.35.1 ([#510](https://github.com/rknightion/grafana-cloud-vending-machine/issues/510)) ([09da80f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/09da80f1088be717db045673cb62283fda4cde52))
* **deps:** update rknightion/.github action to v1.54.0 ([#476](https://github.com/rknightion/grafana-cloud-vending-machine/issues/476)) ([aec95c7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/aec95c728c9c611560caddb6720fce893122114f))
* **deps:** update rknightion/.github action to v1.54.1 ([#487](https://github.com/rknightion/grafana-cloud-vending-machine/issues/487)) ([36709bd](https://github.com/rknightion/grafana-cloud-vending-machine/commit/36709bd51caf1d46be702c890caa3ec5ea835a44))
* **deps:** update rknightion/.github action to v1.54.2 ([#488](https://github.com/rknightion/grafana-cloud-vending-machine/issues/488)) ([9be9290](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9be929006b422d1a64f618af5be8856f1cab3e7f))
* **deps:** update rknightion/.github action to v1.56.0 ([#493](https://github.com/rknightion/grafana-cloud-vending-machine/issues/493)) ([34c969c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/34c969c14dd36d00d45fcf5c857cc63e4f13eb1f))
* **deps:** update rknightion/.github action to v1.58.0 ([#498](https://github.com/rknightion/grafana-cloud-vending-machine/issues/498)) ([b3fa019](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b3fa0191fa90d45820fd37b77fde2edfa4a39c77))
* **deps:** update rknightion/.github action to v1.60.0 ([#499](https://github.com/rknightion/grafana-cloud-vending-machine/issues/499)) ([b647e73](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b647e737c978f3cbad416bf7cb5d2bf34fc6e0d1))
* **deps:** update rknightion/.github action to v1.63.0 ([#501](https://github.com/rknightion/grafana-cloud-vending-machine/issues/501)) ([c3b98a8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c3b98a8e31b507016818daed195e05291ba50ffc))
* **deps:** update rknightion/.github action to v1.64.0 ([#503](https://github.com/rknightion/grafana-cloud-vending-machine/issues/503)) ([7dac976](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7dac976068ebfe9508a8d726f2d3b6dbc5d03933))
* **deps:** update rknightion/.github action to v1.64.2 ([#506](https://github.com/rknightion/grafana-cloud-vending-machine/issues/506)) ([1d425ed](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1d425edd5524c3944ac03673101a89ac3625468d))
* **deps:** update rknightion/.github action to v1.64.3 ([#509](https://github.com/rknightion/grafana-cloud-vending-machine/issues/509)) ([db20b59](https://github.com/rknightion/grafana-cloud-vending-machine/commit/db20b5979293d971504405856203d59a9d3f2b7c))
* **deps:** update rknightion/.github action to v1.64.4 ([#511](https://github.com/rknightion/grafana-cloud-vending-machine/issues/511)) ([9a3a4ed](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9a3a4ed4deb1f23f1f5611920dbbf9e701ae5e70))
* **deps:** update rknightion/.github action to v1.65.0 ([#512](https://github.com/rknightion/grafana-cloud-vending-machine/issues/512)) ([8f068f9](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8f068f943154965396c0891ce8e26376d29ccae9))
* **deps:** update rknightion/.github action to v1.65.1 ([#514](https://github.com/rknightion/grafana-cloud-vending-machine/issues/514)) ([331e0df](https://github.com/rknightion/grafana-cloud-vending-machine/commit/331e0df19b0ed3d55c03afa4c5e03a6be7605491))
* **deps:** update rknightion/.github action to v1.65.3 ([#521](https://github.com/rknightion/grafana-cloud-vending-machine/issues/521)) ([27e5948](https://github.com/rknightion/grafana-cloud-vending-machine/commit/27e5948e35079c809677cdd77e2c6c3463d53c6f))
* **deps:** update rknightion/.github action to v1.67.1 ([#527](https://github.com/rknightion/grafana-cloud-vending-machine/issues/527)) ([7ead709](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7ead709da3db9be4dbb418de315ba2115808d3d3))
* **deps:** update rknightion/.github action to v1.67.2 ([#531](https://github.com/rknightion/grafana-cloud-vending-machine/issues/531)) ([44c9833](https://github.com/rknightion/grafana-cloud-vending-machine/commit/44c98330bf8159a82bd5c1b1f9574a9f2e6d6123))
* **vended:** sync from rknightion/.github main ([#477](https://github.com/rknightion/grafana-cloud-vending-machine/issues/477)) ([4d6a357](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4d6a357ff5fca4e16ff8d524c48a0d6abf296d98))
* **vended:** sync from rknightion/.github main ([#492](https://github.com/rknightion/grafana-cloud-vending-machine/issues/492)) ([4bfbd93](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4bfbd931875a7b602379ab089bdc86647c81a37c))
* **vended:** sync from rknightion/.github main ([#494](https://github.com/rknightion/grafana-cloud-vending-machine/issues/494)) ([5f0ce6c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5f0ce6cbe7fa46ff88f92b56f095331080c75d30))
* **vended:** sync from rknightion/.github main ([#496](https://github.com/rknightion/grafana-cloud-vending-machine/issues/496)) ([5239a7b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5239a7b1b31447f441203d6ec8ae74664b201fee))
* **vended:** sync from rknightion/.github main ([#497](https://github.com/rknightion/grafana-cloud-vending-machine/issues/497)) ([59c6550](https://github.com/rknightion/grafana-cloud-vending-machine/commit/59c6550c1864e72c195e2431479cf1991cb406aa))
* **vended:** sync from rknightion/.github main ([#500](https://github.com/rknightion/grafana-cloud-vending-machine/issues/500)) ([03877eb](https://github.com/rknightion/grafana-cloud-vending-machine/commit/03877ebce5905e5e395276961fbc6c302be93dca))
* **vended:** sync from rknightion/.github main ([#502](https://github.com/rknightion/grafana-cloud-vending-machine/issues/502)) ([54fdefb](https://github.com/rknightion/grafana-cloud-vending-machine/commit/54fdefb5a3a5bcfbbfd7b24b2c9a8086bfe3da0b))
* **vended:** sync from rknightion/.github main ([#530](https://github.com/rknightion/grafana-cloud-vending-machine/issues/530)) ([9e9e25d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9e9e25d4b4ddeb4115c1f2e70f158857b45e967c))

## [4.0.0](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v3.3.7...v4.0.0) (2026-12-22)


### ⚠ BREAKING CHANGES

* **platform:** make credential sources explicit platform settings ([#473](https://github.com/rknightion/grafana-cloud-vending-machine/issues/473))

### Bug Fixes

* **deps:** build with Go 1.27.5 for GO-2026-7052/7051/7038 ([#406](https://github.com/rknightion/grafana-cloud-vending-machine/issues/406)) ([e15a88d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e15a88dbb1870b38c40dc917cf2f3d58af548b27))
* **deps:** update kubernetes and controller-runtime to v0.37.4 ([#390](https://github.com/rknightion/grafana-cloud-vending-machine/issues/390)) ([91bb5eb](https://github.com/rknightion/grafana-cloud-vending-machine/commit/91bb5eb0189947b0e82323956362ca88cd67714a))
* **deps:** update kubernetes and controller-runtime to v0.38.0 ([#442](https://github.com/rknightion/grafana-cloud-vending-machine/issues/442)) ([b9ef7bd](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b9ef7bd984a2c3f297edfb25cd89aa73db92045e))
* **deps:** update module github.com/crossplane/crossplane-runtime/v2 to v2.5.1 ([#447](https://github.com/rknightion/grafana-cloud-vending-machine/issues/447)) ([23d23b7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/23d23b782cb2b5517e20c172178c258dda113392))
* **deps:** update module k8s.io/apiextensions-apiserver to v0.37.4 ([#391](https://github.com/rknightion/grafana-cloud-vending-machine/issues/391)) ([9b5f245](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9b5f245507bfe4aa756a9cb7d1262df6a6bb08df))
* **function:** pin the published function package ([#474](https://github.com/rknightion/grafana-cloud-vending-machine/issues/474)) ([8a5dbe2](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8a5dbe21e91b126e4f935ee2d7171a9c580be65e))
* **platform:** make credential sources explicit platform settings ([#473](https://github.com/rknightion/grafana-cloud-vending-machine/issues/473)) ([bd0fe6a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/bd0fe6a63a05f3efe5d48f74b279a37445ecbbdf))


### Documentation

* keep project-specific checks and remove repeated instructions ([#429](https://github.com/rknightion/grafana-cloud-vending-machine/issues/429)) ([7786afc](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7786afc24e17dcc1f0abd7b53994f17e89bc52eb))
* link the external project catalogue row to its example ([#421](https://github.com/rknightion/grafana-cloud-vending-machine/issues/421)) ([a6ba955](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a6ba95549db799a69e0c6d82fe8cf3ae6f40ee64))
* **loop:** align LOOP.md landing rules and add ci-budget ([#360](https://github.com/rknightion/grafana-cloud-vending-machine/issues/360)) ([f0796ef](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f0796ef4dbba1448af8a9c1d3de0c9fd118847f3))
* optimise GitHub README and visuals for discoverability ([#462](https://github.com/rknightion/grafana-cloud-vending-machine/issues/462)) ([0f9abb9](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0f9abb906e6c104d7065d03e7abacf97f175834d))
* refresh documentation for changes since v3.3.7 ([#475](https://github.com/rknightion/grafana-cloud-vending-machine/issues/475)) ([6743d2c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6743d2c88677314bb18a95afb80c600d62646707))
* remove stale 1.0 release-hold prose and align v2.15.0 provider refs ([#467](https://github.com/rknightion/grafana-cloud-vending-machine/issues/467)) ([6898af9](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6898af98c0bd6ae7a79ce031b396a90aab6374a4))
* restore the project heading and link to catalogue examples ([#420](https://github.com/rknightion/grafana-cloud-vending-machine/issues/420)) ([eb12cab](https://github.com/rknightion/grafana-cloud-vending-machine/commit/eb12cab8a5ffaae866237d154679809bf98f50d9))


### Miscellaneous Chores

* **deps:** lock file maintenance ([#419](https://github.com/rknightion/grafana-cloud-vending-machine/issues/419)) ([d22d597](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d22d5973845308376f795736bb6dd38e22a9d9c3))
* **deps:** update dependency astral-sh/uv to v0.13.13 ([#364](https://github.com/rknightion/grafana-cloud-vending-machine/issues/364)) ([fa3f295](https://github.com/rknightion/grafana-cloud-vending-machine/commit/fa3f2957f02185c8da3e4ef8f16c56cb820172fd))
* **deps:** update dependency astral-sh/uv to v0.13.14 ([#403](https://github.com/rknightion/grafana-cloud-vending-machine/issues/403)) ([06afeb2](https://github.com/rknightion/grafana-cloud-vending-machine/commit/06afeb2ef4b9e58818268150ca1b63ebe1a3487d))
* **deps:** update dependency astral-sh/uv to v0.13.15 ([#414](https://github.com/rknightion/grafana-cloud-vending-machine/issues/414)) ([e506a06](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e506a063df007f554b17b7c5f7c883199c307fd8))
* **deps:** update dependency astral-sh/uv to v0.13.16 ([#432](https://github.com/rknightion/grafana-cloud-vending-machine/issues/432)) ([2678efe](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2678efedac3f789faec24e897f920e67f81ae1d4))
* **deps:** update dependency astral-sh/uv to v0.13.17 ([#440](https://github.com/rknightion/grafana-cloud-vending-machine/issues/440)) ([7c626e3](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7c626e34ae4a572e1a93315f1c3933b8dfad7a80))
* **deps:** update dependency astral-sh/uv to v0.14.0 ([#448](https://github.com/rknightion/grafana-cloud-vending-machine/issues/448)) ([4348b5e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4348b5e05a2d595336ef2e5a8d47284c754d20bf))
* **deps:** update dependency golangci/golangci-lint to v2.16.0 ([#392](https://github.com/rknightion/grafana-cloud-vending-machine/issues/392)) ([08c6c42](https://github.com/rknightion/grafana-cloud-vending-machine/commit/08c6c42e752fc2c81f437be598f84f4b1df4305c))
* **deps:** update dependency just to v1.60.0 ([#461](https://github.com/rknightion/grafana-cloud-vending-machine/issues/461)) ([66968f8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/66968f865b37049510f4a5d0ddf85c182b980cdf))
* **deps:** update dependency node to v26 ([#388](https://github.com/rknightion/grafana-cloud-vending-machine/issues/388)) ([f9a722c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f9a722c2a041f613e1ba7479f7f4e88c04c02dc0))
* **deps:** update ghcr.io/sigstore/cosign/cosign docker tag to v3.1.7 ([#446](https://github.com/rknightion/grafana-cloud-vending-machine/issues/446)) ([55eea0a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/55eea0a638750359b93d78577f888807c67f2aed))
* **deps:** update golang docker tag to v1.27.5 ([#378](https://github.com/rknightion/grafana-cloud-vending-machine/issues/378)) ([7bd9752](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7bd9752143860b17480d3b7cb30107b8795edbe2))
* **deps:** update golang:1.27.5 docker digest to 1369415 ([#407](https://github.com/rknightion/grafana-cloud-vending-machine/issues/407)) ([d3f7151](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d3f71512f688f6d6ee9537b6c17250704bbfb400))
* **deps:** update golang:1.27.5 docker digest to 3e9fdd8 ([#460](https://github.com/rknightion/grafana-cloud-vending-machine/issues/460)) ([c702317](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c7023178f60dc52266b1854e41c8200639f4b710))
* **deps:** update golang:1.27.5 docker digest to 4e7a11d ([#456](https://github.com/rknightion/grafana-cloud-vending-machine/issues/456)) ([51f6f0d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/51f6f0d6af9f674cb67b78311fbedff061800e5f))
* **deps:** update golang:1.27.5 docker digest to 69a6673 ([#408](https://github.com/rknightion/grafana-cloud-vending-machine/issues/408)) ([cdbaf8a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/cdbaf8a81d446442d39de7f6eb2f237f54833269))
* **deps:** update golang:1.27.5 docker digest to 6d027ef ([#455](https://github.com/rknightion/grafana-cloud-vending-machine/issues/455)) ([7b37c23](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7b37c23e5074d545e39e9de053e0cf6111b7733a))
* **deps:** update golang:1.27.5 docker digest to 6db9523 ([#389](https://github.com/rknightion/grafana-cloud-vending-machine/issues/389)) ([145f63e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/145f63ebd1187e00cf49dfaf725d6418475ead52))
* **deps:** update golang:1.27.5 docker digest to ccd523e ([#381](https://github.com/rknightion/grafana-cloud-vending-machine/issues/381)) ([0a87afa](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0a87afabb1cf915ab5ddfab7d48ed975f6a5b77e))
* **deps:** update golangci/golangci-lint-action action to v10 ([#457](https://github.com/rknightion/grafana-cloud-vending-machine/issues/457)) ([87ac33e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/87ac33e9f29d634020a2f69864f42e8f0a6f3065))
* **deps:** update googleapis/release-please-action action to v5.0.1 ([#384](https://github.com/rknightion/grafana-cloud-vending-machine/issues/384)) ([9d87985](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9d87985ca8d7f8abafc3f9dc100ca5517fc74776))
* **deps:** update googleapis/release-please-action action to v5.0.2 ([#399](https://github.com/rknightion/grafana-cloud-vending-machine/issues/399)) ([1d28c70](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1d28c70cdea7ef6bcd62457f2b0fca927dfe879d))
* **deps:** update googleapis/release-please-action action to v5.0.3 ([#422](https://github.com/rknightion/grafana-cloud-vending-machine/issues/422)) ([9199ab7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9199ab7df4878310c869857f155f75f39de45701))
* **deps:** update googleapis/release-please-action action to v5.0.4 ([#450](https://github.com/rknightion/grafana-cloud-vending-machine/issues/450)) ([8900827](https://github.com/rknightion/grafana-cloud-vending-machine/commit/89008275ee27463bcaa83b6fc85094cdb0102378))
* **deps:** update module golang.org/x/tools to v0.53.0 ([#386](https://github.com/rknightion/grafana-cloud-vending-machine/issues/386)) ([e5e4658](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e5e4658217b534f5dd0d79a44a217c8b1a9ac897))
* **deps:** update module golang.org/x/tools to v0.54.0 ([#400](https://github.com/rknightion/grafana-cloud-vending-machine/issues/400)) ([c117f13](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c117f13a9b578b474315f14692bb87c570bf09fb))
* **deps:** update rknightion/.github action to v1.42.4 ([#361](https://github.com/rknightion/grafana-cloud-vending-machine/issues/361)) ([dedf15b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/dedf15b96fca73fa184afd96e2c6c81a010379b6))
* **deps:** update rknightion/.github action to v1.42.4 ([#362](https://github.com/rknightion/grafana-cloud-vending-machine/issues/362)) ([064c51c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/064c51c83ebfdf3795a94b50b79f4616272f84fa))
* **deps:** update rknightion/.github action to v1.42.5 ([#366](https://github.com/rknightion/grafana-cloud-vending-machine/issues/366)) ([2a1fc8d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2a1fc8d6f3ac5b25ab08d466f18d8a9f219d8c53))
* **deps:** update rknightion/.github action to v1.42.5 ([#367](https://github.com/rknightion/grafana-cloud-vending-machine/issues/367)) ([cdfbb2c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/cdfbb2c557ee1ccdda97db1f1295211ad71285be))
* **deps:** update rknightion/.github action to v1.43.0 ([#368](https://github.com/rknightion/grafana-cloud-vending-machine/issues/368)) ([3d5cbf6](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3d5cbf666efbac12776520b1c8b601b3a3d19bca))
* **deps:** update rknightion/.github action to v1.43.0 ([#369](https://github.com/rknightion/grafana-cloud-vending-machine/issues/369)) ([aad926a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/aad926af0a4fc57ce134d19f77f2c263e048bbf8))
* **deps:** update rknightion/.github action to v1.44.0 ([#370](https://github.com/rknightion/grafana-cloud-vending-machine/issues/370)) ([6992bd6](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6992bd6b3668291e4d1a09442f3e4d82967050ba))
* **deps:** update rknightion/.github action to v1.44.0 ([#371](https://github.com/rknightion/grafana-cloud-vending-machine/issues/371)) ([18db408](https://github.com/rknightion/grafana-cloud-vending-machine/commit/18db408dcb37193b0071cef083387a97825d3edd))
* **deps:** update rknightion/.github action to v1.45.0 ([#372](https://github.com/rknightion/grafana-cloud-vending-machine/issues/372)) ([3eeada7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3eeada7392ad06a05001d5f5cc72912ea58aad33))
* **deps:** update rknightion/.github action to v1.45.0 ([#373](https://github.com/rknightion/grafana-cloud-vending-machine/issues/373)) ([60e349b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/60e349b7468daa8ebd4c164126894108c6a78d0d))
* **deps:** update rknightion/.github action to v1.45.1 ([#374](https://github.com/rknightion/grafana-cloud-vending-machine/issues/374)) ([f31e072](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f31e072621bec5c1d3b04e6839bc14afcd6cd34c))
* **deps:** update rknightion/.github action to v1.45.1 ([#375](https://github.com/rknightion/grafana-cloud-vending-machine/issues/375)) ([c5452fe](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c5452fe1d5332046a4d7eecced733495aacdc9f1))
* **deps:** update rknightion/.github action to v1.45.2 ([#376](https://github.com/rknightion/grafana-cloud-vending-machine/issues/376)) ([7d1cfa7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7d1cfa73a6599d9f6e4ad2a361287290afe3e643))
* **deps:** update rknightion/.github action to v1.45.2 ([#377](https://github.com/rknightion/grafana-cloud-vending-machine/issues/377)) ([63c5c08](https://github.com/rknightion/grafana-cloud-vending-machine/commit/63c5c083e7b124dc21301f9f824ddbafc3063c7a))
* **deps:** update rknightion/.github action to v1.47.0 ([#382](https://github.com/rknightion/grafana-cloud-vending-machine/issues/382)) ([07bb8b1](https://github.com/rknightion/grafana-cloud-vending-machine/commit/07bb8b1750b30f9c40010ef77f8d8d7b8f3c48e2))
* **deps:** update rknightion/.github action to v1.47.0 ([#383](https://github.com/rknightion/grafana-cloud-vending-machine/issues/383)) ([1fd3a86](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1fd3a868132af2d960f596d288b244d69bac6846))
* **deps:** update rknightion/.github action to v1.47.1 ([#394](https://github.com/rknightion/grafana-cloud-vending-machine/issues/394)) ([a272cf1](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a272cf1a376d03edcea9cbd8bfb9e007eeacf9ce))
* **deps:** update rknightion/.github action to v1.47.1 ([#395](https://github.com/rknightion/grafana-cloud-vending-machine/issues/395)) ([9d530ee](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9d530ee6b082a33fa6dcbf81c1a082cb8e07275d))
* **deps:** update rknightion/.github action to v1.48.0 ([#397](https://github.com/rknightion/grafana-cloud-vending-machine/issues/397)) ([ce83865](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ce83865f44b882afaedbf3e78e8be95d9f3ee3d8))
* **deps:** update rknightion/.github action to v1.48.0 ([#398](https://github.com/rknightion/grafana-cloud-vending-machine/issues/398)) ([5de38d6](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5de38d649afd593df1db2a5c77a29155fc9a3b72))
* **deps:** update rknightion/.github action to v1.48.1 ([#401](https://github.com/rknightion/grafana-cloud-vending-machine/issues/401)) ([7f367d3](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7f367d341e64c8898b72b2de819979b278390f69))
* **deps:** update rknightion/.github action to v1.48.1 ([#402](https://github.com/rknightion/grafana-cloud-vending-machine/issues/402)) ([5c10bee](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5c10bee77f4d2f96db54dc75f04cba2a0ec7aa9c))
* **deps:** update rknightion/.github action to v1.48.2 ([#404](https://github.com/rknightion/grafana-cloud-vending-machine/issues/404)) ([e5b8bd4](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e5b8bd4061029795a6e164c35671180706c30f15))
* **deps:** update rknightion/.github action to v1.48.2 ([#405](https://github.com/rknightion/grafana-cloud-vending-machine/issues/405)) ([779cc1c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/779cc1c35cae5856c55de2d2724ee19986726bfc))
* **deps:** update rknightion/.github action to v1.48.3 ([#409](https://github.com/rknightion/grafana-cloud-vending-machine/issues/409)) ([dec591b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/dec591bc1f18c692fab7a88e6cc3bf53a2b460d9))
* **deps:** update rknightion/.github action to v1.48.3 ([#410](https://github.com/rknightion/grafana-cloud-vending-machine/issues/410)) ([3dc80dc](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3dc80dc637a8d3a51f0016268c20c753a9c2287b))
* **deps:** update rknightion/.github action to v1.49.0 ([#412](https://github.com/rknightion/grafana-cloud-vending-machine/issues/412)) ([2e8f61a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2e8f61a689ba4a98130c4e8ecb8c326f96c94161))
* **deps:** update rknightion/.github action to v1.49.0 ([#413](https://github.com/rknightion/grafana-cloud-vending-machine/issues/413)) ([c585716](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c585716ed9126c04e26b4c085b00a6e29d710c1d))
* **deps:** update rknightion/.github action to v1.49.1 ([#415](https://github.com/rknightion/grafana-cloud-vending-machine/issues/415)) ([167129d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/167129dec1b069c514306a46deb48d9aec41f084))
* **deps:** update rknightion/.github action to v1.49.1 ([#416](https://github.com/rknightion/grafana-cloud-vending-machine/issues/416)) ([a0abec0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a0abec0ba4294c809277ec8b5553d1725ab2a019))
* **deps:** update rknightion/.github action to v1.50.0 ([#417](https://github.com/rknightion/grafana-cloud-vending-machine/issues/417)) ([d3ab414](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d3ab414fe56758881d09517aabaeba4676edc3b4))
* **deps:** update rknightion/.github action to v1.50.0 ([#418](https://github.com/rknightion/grafana-cloud-vending-machine/issues/418)) ([9ec4a9a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9ec4a9a8e4e7711fb8ffc81691e564ac7a525699))
* **deps:** update rknightion/.github action to v1.50.1 ([#423](https://github.com/rknightion/grafana-cloud-vending-machine/issues/423)) ([c693a99](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c693a99a653bdc8209141c7172ff9bc5c372c6d9))
* **deps:** update rknightion/.github action to v1.50.1 ([#424](https://github.com/rknightion/grafana-cloud-vending-machine/issues/424)) ([df52177](https://github.com/rknightion/grafana-cloud-vending-machine/commit/df52177e1a79c4628044cfd6afc07c051504df74))
* **deps:** update rknightion/.github action to v1.50.2 ([#425](https://github.com/rknightion/grafana-cloud-vending-machine/issues/425)) ([d31f8b7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d31f8b7bab7db1095447a144e7cf94a9069fdc65))
* **deps:** update rknightion/.github action to v1.50.2 ([#426](https://github.com/rknightion/grafana-cloud-vending-machine/issues/426)) ([60f2a82](https://github.com/rknightion/grafana-cloud-vending-machine/commit/60f2a82275c7ee8191b3cca3ecb9459a2b48ea3f))
* **deps:** update rknightion/.github action to v1.50.3 ([#430](https://github.com/rknightion/grafana-cloud-vending-machine/issues/430)) ([2792019](https://github.com/rknightion/grafana-cloud-vending-machine/commit/27920190ffcbb32b41c74b593a1507fbcfdc5cb4))
* **deps:** update rknightion/.github action to v1.50.3 ([#431](https://github.com/rknightion/grafana-cloud-vending-machine/issues/431)) ([6bb9f95](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6bb9f955efc6a18c970237e7df82dc375b1eeb2e))
* **deps:** update rknightion/.github action to v1.50.4 ([#435](https://github.com/rknightion/grafana-cloud-vending-machine/issues/435)) ([5a53fa4](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5a53fa4e81eb771ff6ab9eef8cb588995aa6567b))
* **deps:** update rknightion/.github action to v1.50.4 ([#436](https://github.com/rknightion/grafana-cloud-vending-machine/issues/436)) ([5bfeada](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5bfeada3b9d6895d2bf4f78dc824b407c7d6e19b))
* **deps:** update rknightion/.github action to v1.50.5 ([#443](https://github.com/rknightion/grafana-cloud-vending-machine/issues/443)) ([9ba649b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9ba649b68d21dc09a1ab0b02c22d3d7b4289927a))
* **deps:** update rknightion/.github action to v1.50.5 ([#444](https://github.com/rknightion/grafana-cloud-vending-machine/issues/444)) ([86104df](https://github.com/rknightion/grafana-cloud-vending-machine/commit/86104df11e84c66ef5b151dd66da926cf1245f4c))
* **deps:** update rknightion/.github action to v1.50.6 ([#451](https://github.com/rknightion/grafana-cloud-vending-machine/issues/451)) ([404ba50](https://github.com/rknightion/grafana-cloud-vending-machine/commit/404ba507acba2f141fd947c2d038d815a3efa4b9))
* **deps:** update rknightion/.github action to v1.50.6 ([#452](https://github.com/rknightion/grafana-cloud-vending-machine/issues/452)) ([e301c52](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e301c52fe33bdaaf83728ad74fc59a1260d52f46))
* **deps:** update rknightion/.github action to v1.51.0 ([#453](https://github.com/rknightion/grafana-cloud-vending-machine/issues/453)) ([129c1c1](https://github.com/rknightion/grafana-cloud-vending-machine/commit/129c1c18961c3d443ef365287508c63e6341a2ed))
* **deps:** update rknightion/.github action to v1.51.0 ([#454](https://github.com/rknightion/grafana-cloud-vending-machine/issues/454)) ([2c3d238](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2c3d238651a0812d9a8acfa2ab41a5df26f0faf8))
* **deps:** update rknightion/.github action to v1.52.0 ([#458](https://github.com/rknightion/grafana-cloud-vending-machine/issues/458)) ([d8bba7a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d8bba7a28266d7f2eae3ff0c0bde77c315f26fea))
* **deps:** update rknightion/.github action to v1.52.0 ([#459](https://github.com/rknightion/grafana-cloud-vending-machine/issues/459)) ([e41bca8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e41bca879c3f763e71502e5c2708f274e86127cd))
* **deps:** update rknightion/.github action to v1.52.2 ([#463](https://github.com/rknightion/grafana-cloud-vending-machine/issues/463)) ([e45b439](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e45b439af6d2eb8dcfdb55f7503f6df14c72ed3d))
* **deps:** update rknightion/.github action to v1.52.2 ([#464](https://github.com/rknightion/grafana-cloud-vending-machine/issues/464)) ([c0794d4](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c0794d48d7bb0c59fe0f6b391489bf38bc233222))
* **deps:** update rknightion/.github action to v1.52.3 ([#465](https://github.com/rknightion/grafana-cloud-vending-machine/issues/465)) ([55580d3](https://github.com/rknightion/grafana-cloud-vending-machine/commit/55580d3eb7203d7cecd1e5826e80b9a979ce821e))
* **deps:** update rknightion/.github action to v1.52.3 ([#466](https://github.com/rknightion/grafana-cloud-vending-machine/issues/466)) ([0230c92](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0230c92a5c1cec0042a1e6e0ddc01c76739d63d0))
* **deps:** update rknightion/.github action to v1.53.0 ([#470](https://github.com/rknightion/grafana-cloud-vending-machine/issues/470)) ([ad5f270](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ad5f2706eaac0e6b8bfabdf1365f41470075b86a))
* **vended:** sync from rknightion/.github main ([#365](https://github.com/rknightion/grafana-cloud-vending-machine/issues/365)) ([d5b85f7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d5b85f74883154e94e68340453d1c534ece4794b))
* **vended:** sync from rknightion/.github main ([#393](https://github.com/rknightion/grafana-cloud-vending-machine/issues/393)) ([9562820](https://github.com/rknightion/grafana-cloud-vending-machine/commit/95628203441ba9e463e258256b997748888876d8))
* **vended:** sync from rknightion/.github main ([#396](https://github.com/rknightion/grafana-cloud-vending-machine/issues/396)) ([c0ca5c7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c0ca5c7cfd1c120759bcdafc4b8dacfa4d5429f4))
* **vended:** sync from rknightion/.github main ([#411](https://github.com/rknightion/grafana-cloud-vending-machine/issues/411)) ([958d924](https://github.com/rknightion/grafana-cloud-vending-machine/commit/958d9240a58c399faceee922ca3d9b28915b6342))
* **vended:** sync from rknightion/.github main ([#427](https://github.com/rknightion/grafana-cloud-vending-machine/issues/427)) ([4aa8d0e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4aa8d0e32b4db9752baa76b5d87587ba06f2904c))
* **vended:** sync from rknightion/.github main ([#428](https://github.com/rknightion/grafana-cloud-vending-machine/issues/428)) ([e2caf6a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e2caf6ac991e96bdefeb60b9fc48de25762af863))
* **vended:** sync from rknightion/.github main ([#433](https://github.com/rknightion/grafana-cloud-vending-machine/issues/433)) ([a07aa13](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a07aa1360be90d74a225b6588974dcc9587bfa95))
* **vended:** sync from rknightion/.github main ([#434](https://github.com/rknightion/grafana-cloud-vending-machine/issues/434)) ([7b8c14b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7b8c14b54cecb281d9950caecd7f26b41fb755d4))
* **vended:** sync from rknightion/.github main ([#437](https://github.com/rknightion/grafana-cloud-vending-machine/issues/437)) ([9cb334c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9cb334c65cd67e7b83e7445a9eabb8e0ac0724d0))
* **vended:** sync from rknightion/.github main ([#438](https://github.com/rknightion/grafana-cloud-vending-machine/issues/438)) ([386bd5e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/386bd5e0e332500522b74db0ba437b549ab724b4))
* **vended:** sync from rknightion/.github main ([#441](https://github.com/rknightion/grafana-cloud-vending-machine/issues/441)) ([974a14f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/974a14fe1828e60bfc1bc4908d3fc8b269b29a25))
* **vended:** sync from rknightion/.github main ([#445](https://github.com/rknightion/grafana-cloud-vending-machine/issues/445)) ([dd5be78](https://github.com/rknightion/grafana-cloud-vending-machine/commit/dd5be78a22ce7e579e94789bde4e6da588c4fedc))
* **vended:** sync from rknightion/.github main ([#449](https://github.com/rknightion/grafana-cloud-vending-machine/issues/449)) ([49fd5d2](https://github.com/rknightion/grafana-cloud-vending-machine/commit/49fd5d2e54af4956fc8a8299efaae31e269a4946))

## [3.3.7](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v3.3.6...v3.3.7) (2026-12-03)


### Bug Fixes

* **deps:** bump x/net and align security workflows ([cbe5c19](https://github.com/rknightion/grafana-cloud-vending-machine/commit/cbe5c194d1e205129f29c77bc2d74bdf286997e9))
* **deps:** update kubernetes and controller-runtime to v0.37.3 ([#308](https://github.com/rknightion/grafana-cloud-vending-machine/issues/308)) ([65f3ca0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/65f3ca063bf2cb1ff27a6391badd8e0198ecc7ae))
* **deps:** update module github.com/crossplane/crossplane-runtime/v2 to v2.5.0 ([#296](https://github.com/rknightion/grafana-cloud-vending-machine/issues/296)) ([641389a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/641389a41ad2067df86c1f40300f4caee3e14a3a))
* **deps:** update module github.com/crossplane/crossplane/apis/v2 to v2.5.0 ([#297](https://github.com/rknightion/grafana-cloud-vending-machine/issues/297)) ([0a52045](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0a52045785ecaf8ef508c205d711d1453052ede6))
* **deps:** update module k8s.io/apiextensions-apiserver to v0.37.3 ([#310](https://github.com/rknightion/grafana-cloud-vending-machine/issues/310)) ([36fa2a1](https://github.com/rknightion/grafana-cloud-vending-machine/commit/36fa2a12e10047e3d1780acd501c4ce29688b443))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.25.3 ([#250](https://github.com/rknightion/grafana-cloud-vending-machine/issues/250)) ([0ede189](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0ede1898f393dc87960bc8fe5d0c33ee27b46425))
* **docs:** stop diagram pages loading external fonts ([#357](https://github.com/rknightion/grafana-cloud-vending-machine/issues/357)) ([0c367c9](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0c367c96847c0b9fd1cdbfcb7de82ba435476c4c))
* **scan:** skip go.sum in the architecture-acronym check ([#302](https://github.com/rknightion/grafana-cloud-vending-machine/issues/302)) ([f202288](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f2022881ee3b95767e0d019b2d23ae13e4797eef))


### Documentation

* add complete vending-machine diagram export collection ([#232](https://github.com/rknightion/grafana-cloud-vending-machine/issues/232)) ([0391731](https://github.com/rknightion/grafana-cloud-vending-machine/commit/039173125dffc4d9d8edc570bbad23e75a9a0416))
* cut over to GitHub issues for tracking ([#221](https://github.com/rknightion/grafana-cloud-vending-machine/issues/221)) ([a3d7b01](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a3d7b011c6b975d9e17110c994911e45e2617d60))
* note that a pull request edit re-runs Validate ([#223](https://github.com/rknightion/grafana-cloud-vending-machine/issues/223)) ([6bf5e79](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6bf5e7915f3cfbb245fb015c11797285c9aeb321))
* use open issues labelled ready as the queue ([#349](https://github.com/rknightion/grafana-cloud-vending-machine/issues/349)) ([45c6a79](https://github.com/rknightion/grafana-cloud-vending-machine/commit/45c6a791effbbad330a207a68e13c77192317a4c))


### Miscellaneous Chores

* add Cursor Cloud environment ([#241](https://github.com/rknightion/grafana-cloud-vending-machine/issues/241)) ([56c3f52](https://github.com/rknightion/grafana-cloud-vending-machine/commit/56c3f52b4ce8eebf00a0a5fe9aa72f2cbfc44162))
* commit the tracker id map ([#220](https://github.com/rknightion/grafana-cloud-vending-machine/issues/220)) ([8bd89dc](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8bd89dccbb4ff1712dba6059447f60f9c10e74e2))
* **cursor:** configure vending machine review ([#239](https://github.com/rknightion/grafana-cloud-vending-machine/issues/239)) ([6583578](https://github.com/rknightion/grafana-cloud-vending-machine/commit/65835783940c60a061c0d53ead810d73b8aa3b29))
* **deps:** update actions/checkout action to v7.0.1 ([#244](https://github.com/rknightion/grafana-cloud-vending-machine/issues/244)) ([2a318c9](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2a318c9fccc1522e6b2a7f57a7d10f86c4701a36))
* **deps:** update actions/download-artifact action to v8.0.2 ([#245](https://github.com/rknightion/grafana-cloud-vending-machine/issues/245)) ([8de1051](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8de1051e31e45a81769f1caa93de52c1a3a6fb19))
* **deps:** update actions/setup-go action to v7.1.0 ([#251](https://github.com/rknightion/grafana-cloud-vending-machine/issues/251)) ([06c2ad8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/06c2ad875b87c152b4034be11a93f5ac1544ba9c))
* **deps:** update actions/upload-artifact action to v7.0.2 ([#246](https://github.com/rknightion/grafana-cloud-vending-machine/issues/246)) ([cd0689c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/cd0689cd92e2ae4bc7be677811575a83d1cadd20))
* **deps:** update anchore/sbom-action action to v0.24.4 ([#299](https://github.com/rknightion/grafana-cloud-vending-machine/issues/299)) ([c9ed49f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c9ed49f7bb1eb551f5aa56c680eb082241daa654))
* **deps:** update docker/build-push-action action to v7.4.0 ([#252](https://github.com/rknightion/grafana-cloud-vending-machine/issues/252)) ([e541984](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e541984cdad5dbb0f8fcca707e8bfae99fdfcd01))
* **deps:** update docker/dockerfile:1 docker digest to 572cebb ([#258](https://github.com/rknightion/grafana-cloud-vending-machine/issues/258)) ([89c731e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/89c731e9c2ba4beee54b6c46093cef896636b8e8))
* **deps:** update docker/login-action action to v4.8.0 ([#253](https://github.com/rknightion/grafana-cloud-vending-machine/issues/253)) ([0703234](https://github.com/rknightion/grafana-cloud-vending-machine/commit/07032344221aaaf80a336cd5702f5042499b1238))
* **deps:** update docker/setup-buildx-action action to v4.4.1 ([#254](https://github.com/rknightion/grafana-cloud-vending-machine/issues/254)) ([eb8d3f7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/eb8d3f7d3f29e1891b3f77d75e6760895852317e))
* **deps:** update gcr.io/distroless/static-debian13:nonroot docker digest to 8ce6dd8 ([#285](https://github.com/rknightion/grafana-cloud-vending-machine/issues/285)) ([ba9f905](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ba9f9054dc3c35267746be547c766c73a34f475f))
* **deps:** update gcr.io/distroless/static-debian13:nonroot docker digest to aafe993 ([#242](https://github.com/rknightion/grafana-cloud-vending-machine/issues/242)) ([6887e28](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6887e288e621f0a60e657efd6486f7808591641f))
* **deps:** update ghcr.io/rknightion/cursor-cloud-base:1 docker digest to 57dcc7d ([#247](https://github.com/rknightion/grafana-cloud-vending-machine/issues/247)) ([93f2315](https://github.com/rknightion/grafana-cloud-vending-machine/commit/93f2315b27d45075ff5c4a0fd52f4b7541651121))
* **deps:** update ghcr.io/sigstore/cosign/cosign docker tag to v3.1.5 ([#304](https://github.com/rknightion/grafana-cloud-vending-machine/issues/304)) ([a6c09fd](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a6c09fdfcedb624c3f4b18b1c6932e677164691f))
* **deps:** update ghcr.io/sigstore/cosign/cosign docker tag to v3.1.6 ([#307](https://github.com/rknightion/grafana-cloud-vending-machine/issues/307)) ([752eff9](https://github.com/rknightion/grafana-cloud-vending-machine/commit/752eff92308e93680ed4b2711a282914e355ddfb))
* **deps:** update golang docker tag to v1.27.4 ([#248](https://github.com/rknightion/grafana-cloud-vending-machine/issues/248)) ([1aba982](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1aba982c48868cbc5055cc499c1789cbb5afff42))
* **deps:** update golang:1.27.3 docker digest to e519d3b ([#243](https://github.com/rknightion/grafana-cloud-vending-machine/issues/243)) ([c57bdc2](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c57bdc2e824a6fbb05cbbfdac2f3da42f5fdc205))
* **deps:** update golang:1.27.4 docker digest to 5f1b98f ([#303](https://github.com/rknightion/grafana-cloud-vending-machine/issues/303)) ([51d079e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/51d079e9a88f6324d94e473b66339dfcc1acd003))
* **deps:** update golang:1.27.4 docker digest to 6c84d96 ([#335](https://github.com/rknightion/grafana-cloud-vending-machine/issues/335)) ([476ebbf](https://github.com/rknightion/grafana-cloud-vending-machine/commit/476ebbf0b58252217d6c990a879dee8457d23775))
* **deps:** update rknightion/.github action to v1.30.11 ([#255](https://github.com/rknightion/grafana-cloud-vending-machine/issues/255)) ([707db8b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/707db8b1a41743b1de5a6d33d40861541dfa6b9e))
* **deps:** update rknightion/.github action to v1.30.12 ([#257](https://github.com/rknightion/grafana-cloud-vending-machine/issues/257)) ([7bb67f6](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7bb67f613070ff3982f1f4c809601150f4963c40))
* **deps:** update rknightion/.github action to v1.30.14 ([#259](https://github.com/rknightion/grafana-cloud-vending-machine/issues/259)) ([3ede424](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3ede424952878ffda56e4386aa3d40ff23254ec7))
* **deps:** update rknightion/.github action to v1.30.15 ([#260](https://github.com/rknightion/grafana-cloud-vending-machine/issues/260)) ([cb23dc3](https://github.com/rknightion/grafana-cloud-vending-machine/commit/cb23dc380c646e017c86977db8fc699b7d28bb6b))
* **deps:** update rknightion/.github action to v1.30.16 ([#262](https://github.com/rknightion/grafana-cloud-vending-machine/issues/262)) ([11786a7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/11786a7de651573a94433a1d1696ec585d1f2dc7))
* **deps:** update rknightion/.github action to v1.30.17 ([#263](https://github.com/rknightion/grafana-cloud-vending-machine/issues/263)) ([8c4f71d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8c4f71d897f7801ae8f6b6fd548f7ae1de7e7b54))
* **deps:** update rknightion/.github action to v1.30.19 ([#265](https://github.com/rknightion/grafana-cloud-vending-machine/issues/265)) ([71ccd02](https://github.com/rknightion/grafana-cloud-vending-machine/commit/71ccd02a7268f5721727e85f6168855d7d208831))
* **deps:** update rknightion/.github action to v1.30.20 ([#266](https://github.com/rknightion/grafana-cloud-vending-machine/issues/266)) ([56f8dc2](https://github.com/rknightion/grafana-cloud-vending-machine/commit/56f8dc2254926113861794f4f8f596fddedb6b7b))
* **deps:** update rknightion/.github action to v1.30.21 ([#267](https://github.com/rknightion/grafana-cloud-vending-machine/issues/267)) ([3d4c62d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3d4c62d3dc2cbadf5acf4f0f879dcbd91379a0ed))
* **deps:** update rknightion/.github action to v1.30.22 ([#268](https://github.com/rknightion/grafana-cloud-vending-machine/issues/268)) ([3389a15](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3389a150109f060f93f0e6de28366d4ab1962648))
* **deps:** update rknightion/.github action to v1.30.23 ([#269](https://github.com/rknightion/grafana-cloud-vending-machine/issues/269)) ([17d478d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/17d478d73c2740fd73ba1742a4a97d7926f33257))
* **deps:** update rknightion/.github action to v1.30.24 ([#270](https://github.com/rknightion/grafana-cloud-vending-machine/issues/270)) ([8ed0e14](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8ed0e14ccbe74ec56bf961cd336b49d042f4f912))
* **deps:** update rknightion/.github action to v1.30.25 ([#271](https://github.com/rknightion/grafana-cloud-vending-machine/issues/271)) ([0b62f81](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0b62f81967994ead12b9a4023c3d6b523fd95756))
* **deps:** update rknightion/.github action to v1.30.26 ([#272](https://github.com/rknightion/grafana-cloud-vending-machine/issues/272)) ([31635f7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/31635f70365f96573a2ca3f6f88bc0e4094e0925))
* **deps:** update rknightion/.github action to v1.30.27 ([#273](https://github.com/rknightion/grafana-cloud-vending-machine/issues/273)) ([f7b6051](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f7b60519926d05ce24ca053f0c08132284f7be15))
* **deps:** update rknightion/.github action to v1.30.28 ([#274](https://github.com/rknightion/grafana-cloud-vending-machine/issues/274)) ([2a8165c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2a8165c75cd0940f9389620f952630cd016fba2a))
* **deps:** update rknightion/.github action to v1.30.29 ([#275](https://github.com/rknightion/grafana-cloud-vending-machine/issues/275)) ([2ad17f3](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2ad17f3c5397af2f43cecfe73086b6b253ee33a5))
* **deps:** update rknightion/.github action to v1.30.30 ([#276](https://github.com/rknightion/grafana-cloud-vending-machine/issues/276)) ([2bf5310](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2bf5310d88bd5cd722488b387beddfe292a6ddee))
* **deps:** update rknightion/.github action to v1.30.31 ([#277](https://github.com/rknightion/grafana-cloud-vending-machine/issues/277)) ([a6ca745](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a6ca745894d8f7345fbc7cb7df46d7b894df1f59))
* **deps:** update rknightion/.github action to v1.30.32 ([#278](https://github.com/rknightion/grafana-cloud-vending-machine/issues/278)) ([acb6272](https://github.com/rknightion/grafana-cloud-vending-machine/commit/acb627263815961ae9c18cdebd751468b9924196))
* **deps:** update rknightion/.github action to v1.30.33 ([#279](https://github.com/rknightion/grafana-cloud-vending-machine/issues/279)) ([6ad08c2](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6ad08c29d7d75491998ee1fe5307052d1dc7be86))
* **deps:** update rknightion/.github action to v1.30.34 ([#280](https://github.com/rknightion/grafana-cloud-vending-machine/issues/280)) ([b79b148](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b79b1482e3de70b9168c01b3d0074f4b25d6ca73))
* **deps:** update rknightion/.github action to v1.30.35 ([#281](https://github.com/rknightion/grafana-cloud-vending-machine/issues/281)) ([1bc8a9f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1bc8a9ff00b5fd6c7fdada95943473f33d4fa660))
* **deps:** update rknightion/.github action to v1.30.36 ([#282](https://github.com/rknightion/grafana-cloud-vending-machine/issues/282)) ([db0bcf0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/db0bcf057923df20bf4e395f08540f0125ccee82))
* **deps:** update rknightion/.github action to v1.31.1 ([#283](https://github.com/rknightion/grafana-cloud-vending-machine/issues/283)) ([bd0db24](https://github.com/rknightion/grafana-cloud-vending-machine/commit/bd0db2461413997b852cf5849973529e78058614))
* **deps:** update rknightion/.github action to v1.31.10 ([#291](https://github.com/rknightion/grafana-cloud-vending-machine/issues/291)) ([de05b96](https://github.com/rknightion/grafana-cloud-vending-machine/commit/de05b965e73175f2672d906a5483595aab6aa2e7))
* **deps:** update rknightion/.github action to v1.31.11 ([#298](https://github.com/rknightion/grafana-cloud-vending-machine/issues/298)) ([dd72187](https://github.com/rknightion/grafana-cloud-vending-machine/commit/dd721876982da1c1961ca258d0f7e661312a144d))
* **deps:** update rknightion/.github action to v1.31.2 ([#284](https://github.com/rknightion/grafana-cloud-vending-machine/issues/284)) ([2aa2726](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2aa2726cdfee389c155a59d22121b89a5abb3cdf))
* **deps:** update rknightion/.github action to v1.31.5 ([#286](https://github.com/rknightion/grafana-cloud-vending-machine/issues/286)) ([37f441d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/37f441dbc3efd5d96bb8ede15915e956a98a066a))
* **deps:** update rknightion/.github action to v1.31.6 ([#287](https://github.com/rknightion/grafana-cloud-vending-machine/issues/287)) ([cb05840](https://github.com/rknightion/grafana-cloud-vending-machine/commit/cb058402a44e1830a52f7a606c58e4812c1b0e1d))
* **deps:** update rknightion/.github action to v1.31.7 ([#288](https://github.com/rknightion/grafana-cloud-vending-machine/issues/288)) ([36b0cb5](https://github.com/rknightion/grafana-cloud-vending-machine/commit/36b0cb50be741f8d76ebd083c4ddb2fa091762cf))
* **deps:** update rknightion/.github action to v1.31.8 ([#289](https://github.com/rknightion/grafana-cloud-vending-machine/issues/289)) ([3579d62](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3579d6219de0241d5b8afdfb3a72465769cce752))
* **deps:** update rknightion/.github action to v1.31.9 ([#290](https://github.com/rknightion/grafana-cloud-vending-machine/issues/290)) ([8061c7a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8061c7acd7fc184f8d375e3e72fdde7ec7c07e34))
* **deps:** update rknightion/.github action to v1.32.7 ([#311](https://github.com/rknightion/grafana-cloud-vending-machine/issues/311)) ([892695b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/892695ba350720697aa06dc3796548f976f63c22))
* **deps:** update rknightion/.github action to v1.32.8 ([#313](https://github.com/rknightion/grafana-cloud-vending-machine/issues/313)) ([f530e76](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f530e76742a67af883d3eea33be8a7f4c76b0317))
* **deps:** update rknightion/.github action to v1.32.9 ([#314](https://github.com/rknightion/grafana-cloud-vending-machine/issues/314)) ([21b7d21](https://github.com/rknightion/grafana-cloud-vending-machine/commit/21b7d212276da9259c589349f9272b7721a082bc))
* **deps:** update rknightion/.github action to v1.33.0 ([#315](https://github.com/rknightion/grafana-cloud-vending-machine/issues/315)) ([827dd9f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/827dd9fbc6705f4f54363a7f4c6efd507a1d283c))
* **deps:** update rknightion/.github action to v1.34.0 ([#316](https://github.com/rknightion/grafana-cloud-vending-machine/issues/316)) ([70ab494](https://github.com/rknightion/grafana-cloud-vending-machine/commit/70ab4947ad085f95a880afa47405de73a4f0a242))
* **deps:** update rknightion/.github action to v1.34.1 ([#318](https://github.com/rknightion/grafana-cloud-vending-machine/issues/318)) ([860b6dd](https://github.com/rknightion/grafana-cloud-vending-machine/commit/860b6dd1f8a1d4f1092e85c1a9acba0adf1acebd))
* **deps:** update rknightion/.github action to v1.35.0 ([#319](https://github.com/rknightion/grafana-cloud-vending-machine/issues/319)) ([cb6a079](https://github.com/rknightion/grafana-cloud-vending-machine/commit/cb6a07951fd518200b87d686ac385cf4331bf5cd))
* **deps:** update rknightion/.github action to v1.36.0 ([#323](https://github.com/rknightion/grafana-cloud-vending-machine/issues/323)) ([99b17ef](https://github.com/rknightion/grafana-cloud-vending-machine/commit/99b17ef98984887bc952d301f1f1e341de2c0af2))
* **deps:** update rknightion/.github action to v1.36.0 ([#324](https://github.com/rknightion/grafana-cloud-vending-machine/issues/324)) ([7d23ce7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7d23ce7699655747d45bb588f0211db69d29a009))
* **deps:** update rknightion/.github action to v1.37.0 ([#325](https://github.com/rknightion/grafana-cloud-vending-machine/issues/325)) ([31e6090](https://github.com/rknightion/grafana-cloud-vending-machine/commit/31e6090b16551b0fbb30abbc34aa464b4c5ae369))
* **deps:** update rknightion/.github action to v1.37.0 ([#326](https://github.com/rknightion/grafana-cloud-vending-machine/issues/326)) ([c29f2ae](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c29f2ae0b210ae56a1628ff75d859e3411d40d84))
* **deps:** update rknightion/.github action to v1.38.0 ([#328](https://github.com/rknightion/grafana-cloud-vending-machine/issues/328)) ([f128516](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f128516cf95243f7e9f462d30fec4225a17721d0))
* **deps:** update rknightion/.github action to v1.38.0 ([#329](https://github.com/rknightion/grafana-cloud-vending-machine/issues/329)) ([5c27459](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5c27459da48dde4fef0ba2b45c7f1f1897460826))
* **deps:** update rknightion/.github action to v1.39.0 ([#330](https://github.com/rknightion/grafana-cloud-vending-machine/issues/330)) ([4217011](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4217011a6b4c67d62024e7cc0fc7d9fe3b0280c7))
* **deps:** update rknightion/.github action to v1.39.0 ([#331](https://github.com/rknightion/grafana-cloud-vending-machine/issues/331)) ([7aa20ce](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7aa20ce63f3c3f39f57e4026a12f275bf4a7f76e))
* **deps:** update rknightion/.github action to v1.40.0 ([#333](https://github.com/rknightion/grafana-cloud-vending-machine/issues/333)) ([2a968f1](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2a968f164ec8571633f65343b176df6a2a82b160))
* **deps:** update rknightion/.github action to v1.40.0 ([#334](https://github.com/rknightion/grafana-cloud-vending-machine/issues/334)) ([ab2b807](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ab2b8071731bb6dc70f317604b38b007385380d6))
* **deps:** update rknightion/.github action to v1.40.1 ([#340](https://github.com/rknightion/grafana-cloud-vending-machine/issues/340)) ([d8467ae](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d8467ae2b128939f9066c72b4233f08c33c37721))
* **deps:** update rknightion/.github action to v1.40.1 ([#341](https://github.com/rknightion/grafana-cloud-vending-machine/issues/341)) ([721d492](https://github.com/rknightion/grafana-cloud-vending-machine/commit/721d4923a7cd65ebc1cb3462757e5834e8582efd))
* **deps:** update rknightion/.github action to v1.41.0 ([#342](https://github.com/rknightion/grafana-cloud-vending-machine/issues/342)) ([4c6f41d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4c6f41d79c5de79e120015f1fa8136a352393b3d))
* **deps:** update rknightion/.github action to v1.41.0 ([#343](https://github.com/rknightion/grafana-cloud-vending-machine/issues/343)) ([5407ccf](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5407ccf85815c37adb7d82886d2477a55ee7813a))
* **deps:** update rknightion/.github action to v1.41.2 ([#347](https://github.com/rknightion/grafana-cloud-vending-machine/issues/347)) ([ab18642](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ab186424b29b764de2a25473cc0481fb74b48dd5))
* **deps:** update rknightion/.github action to v1.41.2 ([#348](https://github.com/rknightion/grafana-cloud-vending-machine/issues/348)) ([ff2806e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ff2806e666c209f84c87d95cde1412f2043a637e))
* **deps:** update rknightion/.github action to v1.42.0 ([#350](https://github.com/rknightion/grafana-cloud-vending-machine/issues/350)) ([3ea2536](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3ea253629fe5c33e34500d8bc70f8b48a02fd83e))
* **deps:** update rknightion/.github action to v1.42.0 ([#351](https://github.com/rknightion/grafana-cloud-vending-machine/issues/351)) ([c4fd5a0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c4fd5a00c9f69d76eb6f0cc64fcb18ac48d0ef08))
* **deps:** update rknightion/.github action to v1.42.1 ([#353](https://github.com/rknightion/grafana-cloud-vending-machine/issues/353)) ([1276243](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1276243f3e9855cf3a90f33857ca5e8f329dda30))
* **deps:** update rknightion/.github action to v1.42.1 ([#354](https://github.com/rknightion/grafana-cloud-vending-machine/issues/354)) ([35642d1](https://github.com/rknightion/grafana-cloud-vending-machine/commit/35642d180b325ee2b64c36633e667b3197d928d2))
* **deps:** update rknightion/.github action to v1.42.2 ([#355](https://github.com/rknightion/grafana-cloud-vending-machine/issues/355)) ([9bd01e8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9bd01e8615f674706d91b4c8280efe8a72d0f5bd))
* **deps:** update rknightion/.github action to v1.42.2 ([#356](https://github.com/rknightion/grafana-cloud-vending-machine/issues/356)) ([baf2f0e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/baf2f0ea8d51081d6f1eb6fc9db478fd2b069fa5))
* **deps:** update sigstore/cosign-installer action to v4.1.3 ([#249](https://github.com/rknightion/grafana-cloud-vending-machine/issues/249)) ([7907ed1](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7907ed198f938f6a24d59eef31b8cfdf6103374f))
* **deps:** update sigstore/cosign-installer action to v4.1.4 ([#305](https://github.com/rknightion/grafana-cloud-vending-machine/issues/305)) ([62bfbd8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/62bfbd8929be630627cba2d82bf6458fae7079a2))
* **deps:** update step-security/harden-runner action to v2.23.0 ([#256](https://github.com/rknightion/grafana-cloud-vending-machine/issues/256)) ([f2275e2](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f2275e236034d1569f3c66480a6ee81affd6d061))
* LOOP.md leaves the gate to hosted CI ([#336](https://github.com/rknightion/grafana-cloud-vending-machine/issues/336)) ([9d5218b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9d5218bdf62e7f868ef63bad7afb520bd1f1f853))
* remove Bugbot config ([#306](https://github.com/rknightion/grafana-cloud-vending-machine/issues/306)) ([226893d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/226893d746c2a162b1dc63f42ce6a40ff3629a0b))
* remove the .cursor folder ([#309](https://github.com/rknightion/grafana-cloud-vending-machine/issues/309)) ([94e3505](https://github.com/rknightion/grafana-cloud-vending-machine/commit/94e3505990f8fbb33fc5362f9c6e713103e980ca))
* remove the frozen Backlog.md board ([#224](https://github.com/rknightion/grafana-cloud-vending-machine/issues/224)) ([8469430](https://github.com/rknightion/grafana-cloud-vending-machine/commit/846943073010d6b10630fd0278d24013bb479cba))
* **vended:** sync from rknightion/.github main ([#225](https://github.com/rknightion/grafana-cloud-vending-machine/issues/225)) ([b19a9ed](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b19a9eded11fc3a7900678175b2ac986a4a6a7fc))
* **vended:** sync from rknightion/.github main ([#226](https://github.com/rknightion/grafana-cloud-vending-machine/issues/226)) ([4bab643](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4bab643f55611ee5972087d1b10540535a814b5f))
* **vended:** sync from rknightion/.github main ([#261](https://github.com/rknightion/grafana-cloud-vending-machine/issues/261)) ([8a7ac03](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8a7ac03ed0352694e2453dfd79bf8fba33688a0d))
* **vended:** sync from rknightion/.github main ([#264](https://github.com/rknightion/grafana-cloud-vending-machine/issues/264)) ([7432757](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7432757df3c365b901f6693a092ac37e5b39290c))
* **vended:** sync from rknightion/.github main ([#293](https://github.com/rknightion/grafana-cloud-vending-machine/issues/293)) ([0664b51](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0664b517dcee6145bd458772a7620838ba2541b6))
* **vended:** sync from rknightion/.github main ([#295](https://github.com/rknightion/grafana-cloud-vending-machine/issues/295)) ([4ac7c0f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4ac7c0f6b34d1324edef33ad8fb8b5ae39a24473))
* **vended:** sync from rknightion/.github main ([#312](https://github.com/rknightion/grafana-cloud-vending-machine/issues/312)) ([3f20b8e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3f20b8ed3bf7c950957e647fc7bbf6ea8dfff4fa))
* **vended:** sync from rknightion/.github main ([#317](https://github.com/rknightion/grafana-cloud-vending-machine/issues/317)) ([8298778](https://github.com/rknightion/grafana-cloud-vending-machine/commit/82987788be0eea96a9162facd2355f63b25650da))
* **vended:** sync from rknightion/.github main ([#321](https://github.com/rknightion/grafana-cloud-vending-machine/issues/321)) ([68fb050](https://github.com/rknightion/grafana-cloud-vending-machine/commit/68fb05036be812d7402e6c0e8a2a5da09b7756c4))
* **vended:** sync from rknightion/.github main ([#322](https://github.com/rknightion/grafana-cloud-vending-machine/issues/322)) ([2d212c5](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2d212c5d4d18dccadb9ebccfb0ea54213c937192))
* **vended:** sync from rknightion/.github main ([#327](https://github.com/rknightion/grafana-cloud-vending-machine/issues/327)) ([2f1fa34](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2f1fa3424195fcd9b949d9f0e981e0c20f96fd8b))
* **vended:** sync from rknightion/.github main ([#332](https://github.com/rknightion/grafana-cloud-vending-machine/issues/332)) ([d4f599f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d4f599fe18a34963e2b4204a5dfa84d0e0311c13))
* **vended:** sync from rknightion/.github main ([#337](https://github.com/rknightion/grafana-cloud-vending-machine/issues/337)) ([c2c49f2](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c2c49f2985b3a709df9eafafd04068fd9a6ac50c))
* **vended:** sync from rknightion/.github main ([#338](https://github.com/rknightion/grafana-cloud-vending-machine/issues/338)) ([6b86326](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6b86326f581c2eb44cfe1539498af191d8710707))
* **vended:** sync from rknightion/.github main ([#339](https://github.com/rknightion/grafana-cloud-vending-machine/issues/339)) ([eae1b4b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/eae1b4bb36d04ec4d4c81d8c93b6318b569a5b9b))
* **vended:** sync from rknightion/.github main ([#344](https://github.com/rknightion/grafana-cloud-vending-machine/issues/344)) ([377ebc5](https://github.com/rknightion/grafana-cloud-vending-machine/commit/377ebc53306d9207c54d0cdfa312372ce1c5be81))
* **vended:** sync from rknightion/.github main ([#345](https://github.com/rknightion/grafana-cloud-vending-machine/issues/345)) ([f908c3a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f908c3abb15b975103baa138ff0ed693e0583f18))
* **vended:** sync from rknightion/.github main ([#346](https://github.com/rknightion/grafana-cloud-vending-machine/issues/346)) ([b157c4f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b157c4fcddc5a45cb0850ac5fb9055b3afab2969))
* **vended:** sync from rknightion/.github main ([#352](https://github.com/rknightion/grafana-cloud-vending-machine/issues/352)) ([51b31b6](https://github.com/rknightion/grafana-cloud-vending-machine/commit/51b31b6dc0f3ff159070fbb7fcf4b1b11fd7f5b3))

## [3.3.6](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v3.3.5...v3.3.6) (2026-11-06)


### Bug Fixes

* **deps:** update kubernetes and controller-runtime to v0.37.2 ([#109](https://github.com/rknightion/grafana-cloud-vending-machine/issues/109)) ([c773675](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c77367584a75ec12c53759885a2001287de94c8b))
* **deps:** update module github.com/crossplane/crossplane-runtime/v2 to v2.4.3 ([#96](https://github.com/rknightion/grafana-cloud-vending-machine/issues/96)) ([a47e965](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a47e9655b5231678390d02ffe247d933d325b788))
* **deps:** update module github.com/crossplane/crossplane/apis/v2 to v2.4.3 ([#97](https://github.com/rknightion/grafana-cloud-vending-machine/issues/97)) ([a140611](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a140611f92bdd40355de5c497bdeb5894f9038e9))


### Miscellaneous Chores

* **deps:** update gcr.io/distroless/static-debian13:nonroot docker digest to 18f4cc2 ([#100](https://github.com/rknightion/grafana-cloud-vending-machine/issues/100)) ([d7d43f8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d7d43f8a201e5550a96cd0fd412aad217aa00729))
* **deps:** update gcr.io/distroless/static-debian13:nonroot docker digest to 25ac8f0 ([#115](https://github.com/rknightion/grafana-cloud-vending-machine/issues/115)) ([4110d9a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4110d9a3d0dc43063aab04f4fea8fec261c09924))
* **deps:** update golang:1.27.3 docker digest to 2669ec9 ([#110](https://github.com/rknightion/grafana-cloud-vending-machine/issues/110)) ([19eb2ac](https://github.com/rknightion/grafana-cloud-vending-machine/commit/19eb2ac70f847332cd8d4d867db0b9591d562b7d))
* **deps:** update golang:1.27.3 docker digest to 2920bb1 ([#111](https://github.com/rknightion/grafana-cloud-vending-machine/issues/111)) ([c7fbf4b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c7fbf4b3b7c5efdc7152b4b67080e39ba1e898eb))
* **deps:** update golang:1.27.3 docker digest to 6f1acc8 ([#105](https://github.com/rknightion/grafana-cloud-vending-machine/issues/105)) ([de69730](https://github.com/rknightion/grafana-cloud-vending-machine/commit/de69730e0811cba777948813ccb11ccfe8473797))
* **deps:** update golang:1.27.3 docker digest to 898838c ([#107](https://github.com/rknightion/grafana-cloud-vending-machine/issues/107)) ([6a2aeb0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6a2aeb0c622c40efc70bb1d92a441e7b9fa61384))
* **deps:** update golang:1.27.3 docker digest to 9048d5e ([#102](https://github.com/rknightion/grafana-cloud-vending-machine/issues/102)) ([6b0b2e0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6b0b2e0776260b72dd5e5226d664c04f6707e609))
* **deps:** update golang:1.27.3 docker digest to 921f611 ([#103](https://github.com/rknightion/grafana-cloud-vending-machine/issues/103)) ([c906b79](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c906b7971d2a9f8394bcc38caa9cc3de1da590f4))
* **deps:** update golang:1.27.3 docker digest to b760209 ([#108](https://github.com/rknightion/grafana-cloud-vending-machine/issues/108)) ([231f26b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/231f26bb1257f9dad6c4a1e57b83ad665881f491))
* **deps:** update golang:1.27.3 docker digest to f20d83a ([#81](https://github.com/rknightion/grafana-cloud-vending-machine/issues/81)) ([0feda65](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0feda654a2a59c4b5ab6679711c6619a0b43f557))
* **deps:** update rknightion/.github action to v1.25.11 ([#83](https://github.com/rknightion/grafana-cloud-vending-machine/issues/83)) ([bd3b8fe](https://github.com/rknightion/grafana-cloud-vending-machine/commit/bd3b8fee228c5ea5bdde7b9c2f758282c2c338f3))
* **deps:** update rknightion/.github action to v1.25.12 ([#84](https://github.com/rknightion/grafana-cloud-vending-machine/issues/84)) ([b27e2ef](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b27e2ef2a581da44928dab5281bef370131a92f5))
* **deps:** update rknightion/.github action to v1.25.13 ([#85](https://github.com/rknightion/grafana-cloud-vending-machine/issues/85)) ([50d3dd2](https://github.com/rknightion/grafana-cloud-vending-machine/commit/50d3dd2f73aa1f43905f8b2a042b1de92011f7ce))
* **deps:** update rknightion/.github action to v1.25.14 ([#86](https://github.com/rknightion/grafana-cloud-vending-machine/issues/86)) ([36ffb10](https://github.com/rknightion/grafana-cloud-vending-machine/commit/36ffb102981fe65efc9c9e8bfc8b01bc657cd41c))
* **deps:** update rknightion/.github action to v1.25.15 ([#87](https://github.com/rknightion/grafana-cloud-vending-machine/issues/87)) ([76984f7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/76984f7ffbedc3efe0fff16e1a5acf5a3ed75b33))
* **deps:** update rknightion/.github action to v1.25.16 ([#88](https://github.com/rknightion/grafana-cloud-vending-machine/issues/88)) ([782ebac](https://github.com/rknightion/grafana-cloud-vending-machine/commit/782ebac0054c60e7c20dd08293532483524034b0))
* **deps:** update rknightion/.github action to v1.25.17 ([#89](https://github.com/rknightion/grafana-cloud-vending-machine/issues/89)) ([2feedf2](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2feedf26968e5357bf920f35a186a49627d7237c))
* **deps:** update rknightion/.github action to v1.25.18 ([#90](https://github.com/rknightion/grafana-cloud-vending-machine/issues/90)) ([0152b45](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0152b4550751cb8537cfe46cebe138960ec239d6))
* **deps:** update rknightion/.github action to v1.25.19 ([#91](https://github.com/rknightion/grafana-cloud-vending-machine/issues/91)) ([da8255a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/da8255a4f4f2666b3cb1ccd85d11af5f83f77009))
* **deps:** update rknightion/.github action to v1.25.20 ([#92](https://github.com/rknightion/grafana-cloud-vending-machine/issues/92)) ([7aa8335](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7aa8335e46c18baa77f5b497070fd4174889a69f))
* **deps:** update rknightion/.github action to v1.25.21 ([#93](https://github.com/rknightion/grafana-cloud-vending-machine/issues/93)) ([0859065](https://github.com/rknightion/grafana-cloud-vending-machine/commit/08590650b90c855800f5ba90ecc0548c632608c8))
* **deps:** update rknightion/.github action to v1.25.22 ([#94](https://github.com/rknightion/grafana-cloud-vending-machine/issues/94)) ([de73400](https://github.com/rknightion/grafana-cloud-vending-machine/commit/de73400947f3ff38570eff684973f8728379b0ea))
* **deps:** update rknightion/.github action to v1.25.24 ([#95](https://github.com/rknightion/grafana-cloud-vending-machine/issues/95)) ([ab8091f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ab8091fc83b81a690822c36c47a6dabb9bf0ae76))
* **deps:** update rknightion/.github action to v1.25.25 ([#98](https://github.com/rknightion/grafana-cloud-vending-machine/issues/98)) ([b15e2dc](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b15e2dcd24eeb02b0b3d587a2d379c26d1d6ec3e))
* **deps:** update rknightion/.github action to v1.25.26 ([#99](https://github.com/rknightion/grafana-cloud-vending-machine/issues/99)) ([6186f05](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6186f0529ddce11577bdaf9cc40b4b7c89c11ded))
* **deps:** update rknightion/.github action to v1.25.27 ([#101](https://github.com/rknightion/grafana-cloud-vending-machine/issues/101)) ([a914fd8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a914fd8ef862da789916ecc585c28dbfd7bdcb5c))
* **deps:** update rknightion/.github action to v1.25.28 ([#106](https://github.com/rknightion/grafana-cloud-vending-machine/issues/106)) ([1eec746](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1eec74611a28038ecbbad4006afddb25d37b7a21))
* **deps:** update rknightion/.github action to v1.25.29 ([#112](https://github.com/rknightion/grafana-cloud-vending-machine/issues/112)) ([08d2ab9](https://github.com/rknightion/grafana-cloud-vending-machine/commit/08d2ab9d3390dac85bb6929a0b57ce92e7665e6c))
* **deps:** update rknightion/.github action to v1.25.30 ([#113](https://github.com/rknightion/grafana-cloud-vending-machine/issues/113)) ([08c83be](https://github.com/rknightion/grafana-cloud-vending-machine/commit/08c83be31b4eb4b6a952f8fc91b2b3ea3d30e3e6))
* **deps:** update rknightion/.github action to v1.25.31 ([#114](https://github.com/rknightion/grafana-cloud-vending-machine/issues/114)) ([7ff4a4b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7ff4a4b68392202a33ffcb74a2ee304d946f320f))
* **deps:** update step-security/harden-runner action to v2.22.3 ([#104](https://github.com/rknightion/grafana-cloud-vending-machine/issues/104)) ([94c8ce1](https://github.com/rknightion/grafana-cloud-vending-machine/commit/94c8ce161f678bf9067f0caa8cebc62af83b2dc2))
* retire migrated CodeRabbit configuration ([02a677b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/02a677b3c2d918f1f71c8910c0663615897e4fe3))

## [3.3.5](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v3.3.4...v3.3.5) (2026-10-21)


### Bug Fixes

* **deps:** align Go 1.27.3 and refresh runtime trust roots ([d1023b4](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d1023b48e3f7299e32bc013f56aceaaee0d0effd))
* **deps:** install the published Go and trust-root update ([9d1b1ae](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9d1b1aeb274e0314557283c8147bddb212418d0b))


### Documentation

* align organization migration with the observed same-identity route ([d77ec23](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d77ec23e2d181ee07f33e0edd94c50b41452f830))
* **backlog:** close the same-identity estate migration ([e0da89c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e0da89c541f7b89510222f9c71a250ddc285ccd5))
* **backlog:** seed the migration guide and connection Secret lifecycle tasks ([667785a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/667785a7b79cb71f4e27a70d9cd2f5e361655dc7))
* distinguish external retention from connection Secret survival ([3c0a5d0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3c0a5d01623b19b7599c0b94b72d1eba24547835))
* publish canonical agent documents ([5a671c9](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5a671c92d2e0bfdb294a2bef9dac0afd66fa1aca))
* publish canonical agent documents ([cceb290](https://github.com/rknightion/grafana-cloud-vending-machine/commit/cceb290dd415c0ea44f0c59ba0c7f4cdc775794d))
* publish canonical agent documents ([ef6d01d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ef6d01d05f5ce27b16d449c4e83539d3bfa95986))


### Miscellaneous Chores

* **deps:** update dependency just to v1.59.0 ([#75](https://github.com/rknightion/grafana-cloud-vending-machine/issues/75)) ([87e38c7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/87e38c772d8a9a4d0dcbf777b3b4dacc2768ae75))
* **deps:** update ghcr.io/sigstore/cosign/cosign docker tag to v3.1.4 ([#78](https://github.com/rknightion/grafana-cloud-vending-machine/issues/78)) ([ecc5388](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ecc53886c262e21a044cfdff38ee3667941b9c94))
* **deps:** update golang docker tag to v1.27.2 ([#70](https://github.com/rknightion/grafana-cloud-vending-machine/issues/70)) ([ed7f3ee](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ed7f3ee79934129c252e9f72789e0cfb1c7c2d96))
* **deps:** update golang docker tag to v1.27.3 ([#77](https://github.com/rknightion/grafana-cloud-vending-machine/issues/77)) ([c8a7489](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c8a7489c0fbb3551b0ee02cdd446be9be3c6ced9))
* **deps:** update golang:1.27.1 docker digest to 162be52 ([#68](https://github.com/rknightion/grafana-cloud-vending-machine/issues/68)) ([5de9c65](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5de9c6516a14f67fbbf565a424c3149156678c47))
* **deps:** update golang:1.27.1 docker digest to 1e93e00 ([#66](https://github.com/rknightion/grafana-cloud-vending-machine/issues/66)) ([722dd3e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/722dd3e68c647b695bde87c9ef1fc4759c2e4204))
* **deps:** update golang:1.27.1 docker digest to 23fe807 ([#65](https://github.com/rknightion/grafana-cloud-vending-machine/issues/65)) ([5080c8c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5080c8c0b7b30b994588473de506f83a43348e6f))
* **deps:** update golang:1.27.2 docker digest to 007a316 ([#72](https://github.com/rknightion/grafana-cloud-vending-machine/issues/72)) ([b9ab08c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b9ab08c9292f687335b0f93a6dcf4247ebcf7f5c))
* **deps:** update golang:1.27.2 docker digest to 8201530 ([#73](https://github.com/rknightion/grafana-cloud-vending-machine/issues/73)) ([b0df394](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b0df39442893adb19adc088f4ac5d8a35c0eb0e0))
* **deps:** update golang:1.27.3 docker digest to 6928d94 ([#79](https://github.com/rknightion/grafana-cloud-vending-machine/issues/79)) ([305fb5a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/305fb5af3756ebf566875dab336072e67df667fe))
* **deps:** update golang:1.27.3 docker digest to f241642 ([#80](https://github.com/rknightion/grafana-cloud-vending-machine/issues/80)) ([c662ef2](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c662ef2c2a3bcbbf23e6bc9194e6224ad59b32cd))
* **deps:** update rknightion/.github action to v1.25.7 ([#71](https://github.com/rknightion/grafana-cloud-vending-machine/issues/71)) ([f4320ed](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f4320edfcc3360ab8719205741273b9d95245c73))
* **deps:** update rknightion/.github action to v1.25.8 ([#74](https://github.com/rknightion/grafana-cloud-vending-machine/issues/74)) ([cb22029](https://github.com/rknightion/grafana-cloud-vending-machine/commit/cb22029cadbada207afb308753fa342988f4ef08))
* **deps:** update step-security/harden-runner action to v2.22.0 ([#67](https://github.com/rknightion/grafana-cloud-vending-machine/issues/67)) ([8915b28](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8915b289ceded9fc1025da3491d05b17af60f242))
* **deps:** update step-security/harden-runner action to v2.22.1 ([#69](https://github.com/rknightion/grafana-cloud-vending-machine/issues/69)) ([83e6df8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/83e6df87fa59080d9bce77f5adcdbe7163450b3c))
* **deps:** update step-security/harden-runner action to v2.22.2 ([#76](https://github.com/rknightion/grafana-cloud-vending-machine/issues/76)) ([75c86c2](https://github.com/rknightion/grafana-cloud-vending-machine/commit/75c86c2f30801c747f2a1cebcf281bd819b2ce58))
* remove the retired fan-out/wave loop protocol ([0bb4c06](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0bb4c06a0df09849bc59c97656122426b152592d))

## [3.3.4](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v3.3.3...v3.3.4) (2026-10-04)


### Documentation

* **agents:** drop stale history, cached facts and restated global rules ([902c147](https://github.com/rknightion/grafana-cloud-vending-machine/commit/902c14701498ace3257137420ce4ee249ff39bd1))
* **backlog:** close provider refresh with reviewed rollout evidence ([4fa4188](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4fa4188bdc656333c3aac03a73fa2cbd4404941c))
* **backlog:** close the HEAD-alias audit task as fixed upstream ([7822215](https://github.com/rknightion/grafana-cloud-vending-machine/commit/78222150610f0b1ca16feb241a19752b6dd96863))
* **backlog:** record authorized migration fallback ([6fd9104](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6fd91046a11a20ec851d19c9e549afd432328eb4))
* **backlog:** retain migration hold after bounded payload failure ([e6dac25](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e6dac259d2e76928779f21613539bb36cb27616c))
* **loop:** adopt the lean LOOP.md and point at the loop contract ([2a3e22a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2a3e22ac96e2050b4a26faa9a8ba93cfde9c2846))
* publish canonical agent documents ([c936de0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c936de0c5e0400a7c5eda726f6b77aac84fbfcf1))
* publish canonical agent documents ([6ae7e94](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6ae7e94ea8854232a6fa74debd4790d05e4c0130))
* publish canonical agent documents ([5d1e3dc](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5d1e3dc2a426573186c1e5612a7574172248c958))


### Miscellaneous Chores

* **deps:** update rknightion/.github action to v1.25.4 ([#62](https://github.com/rknightion/grafana-cloud-vending-machine/issues/62)) ([f69ccb1](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f69ccb1aef4dd0be27c034749d21ef630909cc24))
* **deps:** update rknightion/.github action to v1.25.5 ([#63](https://github.com/rknightion/grafana-cloud-vending-machine/issues/63)) ([6b14d7e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6b14d7e51f633851af164654af67bacd86a0cb4c))
* **scan:** justify the loopwatch receiver allowlist entry ([61cc668](https://github.com/rknightion/grafana-cloud-vending-machine/commit/61cc6684ada390ff1c52e4b00c9b198337db006d))

## [3.3.3](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v3.3.2...v3.3.3) (2026-10-03)


### Bug Fixes

* **provider:** carry in-place rotation onto upstream v2.15.0 ([92202e5](https://github.com/rknightion/grafana-cloud-vending-machine/commit/92202e55b1a79b437c3078e516280bb744c19291))


### Documentation

* **backlog:** admit the bounded provider carry reserve ([d72ec96](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d72ec961249e50918ec9696fcfd580c7a8aaf83d))
* **backlog:** close live in-place rotation acceptance ([6a509ff](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6a509ff73e7b5ca7a7613e437e5a0f2413d7a1d4))
* **backlog:** park the incompatible provider carry reserve ([0dbc6fb](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0dbc6fb27d711329ca9dd51ad49c458575cb3c1b))
* **backlog:** preserve the live rotation observation boundary ([b7fd879](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b7fd87984e23dd9399d41e9e697ac95738c98b53))
* **backlog:** record accepted local migration proof and release pin evidence ([6b855e3](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6b855e338b17272e177e215ce54d6f713ba41070))
* **backlog:** record loop proof and carry admission boundaries ([e9f6b6c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e9f6b6c63702c5e97a63ea55960194958958b290))
* **backlog:** record the live migration containment boundary ([3f2a58f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3f2a58f1313b4cdf1ac2cce604447173b420fce5))
* **loop:** record the revision initialisation grace and identical-pin hook rule ([7299295](https://github.com/rknightion/grafana-cloud-vending-machine/commit/729929542cd54111e77d2a2bec9796c5ac142d60))
* publish canonical agent documents ([8baded3](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8baded3f31774a429dab5594c977416bdb69cffe))

## [3.3.2](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v3.3.1...v3.3.2) (2026-10-02)


### Documentation

* publish canonical agent documents ([2abf558](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2abf55835390bbe653f416e95cc98716cf7cfc11))

## [3.3.1](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v3.3.0...v3.3.1) (2026-10-02)


### Bug Fixes

* **deps:** update module sigs.k8s.io/controller-runtime to v0.25.2 ([#58](https://github.com/rknightion/grafana-cloud-vending-machine/issues/58)) ([6a28015](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6a28015eaa96a5b3aafc343b7d786ee37af0a43b))
* exempt exact republished protocol history lines ([b799100](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b799100cf9ad691a08a18c259ad732029d191f86))
* **function:** pin the published function package ([91ae456](https://github.com/rknightion/grafana-cloud-vending-machine/commit/91ae4568f7866d00e294aff843b92676d701c1b1))


### Documentation

* **backlog:** park replacement at reviewed permission boundary ([d24bdeb](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d24bdeb3e66c763e91a4e0c5cfe54f2b9608c988))
* **backlog:** record live recovery and guarded republication ([4dbbcca](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4dbbcca0b5e6b812c93af24450139fbaf8464f9c))
* **backlog:** record replacement ownership review ([aa9ffb0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/aa9ffb0be0d7cbf12de29ee38b8c400a02dd9d3d))
* publish canonical agent documents ([cc9d3f3](https://github.com/rknightion/grafana-cloud-vending-machine/commit/cc9d3f318b6d55d3c77d7b3bc19967e9814182ec))
* publish canonical agent documents ([37e8b87](https://github.com/rknightion/grafana-cloud-vending-machine/commit/37e8b879361beef4c37831245c459eae81380949))
* publish canonical agent documents ([110d580](https://github.com/rknightion/grafana-cloud-vending-machine/commit/110d580cb39323d1f5a2f9a1f44a4eb74b037d79))
* publish canonical agent documents ([783613d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/783613d5d48ce83243b7561e929155773a7dbcff))
* track symbolic HEAD audit attribution followup ([592deeb](https://github.com/rknightion/grafana-cloud-vending-machine/commit/592deeb105da60e10472642229f6c883e2caf14d))


### Miscellaneous Chores

* **backlog:** track publication guard and carry rebase ([de31d4c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/de31d4ceb3ee729625cf25ec0df616a0b684f78f))

## [3.3.0](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v3.2.0...v3.3.0) (2026-09-30)


### Features

* support end-to-end IRM Slack destinations ([94b0877](https://github.com/rknightion/grafana-cloud-vending-machine/commit/94b0877fe0651ee162ce270da1965d10cce30409))


### Bug Fixes

* allow-list ApplicationSet template source paths ([1687bc7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1687bc711c568089365ac5732dcb71076c3b1800))
* **deps:** update module google.golang.org/protobuf to v1.36.12 ([#56](https://github.com/rknightion/grafana-cloud-vending-machine/issues/56)) ([8361eda](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8361eda2dad9c7066c25cc5e556c619b81e75853))
* exclude linked worktree Git metadata from publication scan ([1e6577f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1e6577fd62a852cd027b9b401227d4cca51357e6))
* pin function package from latest successful publish ([c81eda3](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c81eda36e1e1c8eb3f2d77a8de455bf7db48fcc6))
* pin published IRM Slack destination function ([3a12bd0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3a12bd0260b006484b3400db74801e4fceaba381))
* **provider:** run a carried controller that rotates tokens in place ([f35c8a0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f35c8a039ce79c7fa953cc4e2706e93da4430a42))
* reconcile function pin after automatic dependency update ([a239d12](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a239d1228a0be13ee34c5f4ed49ead3eeae1c5d6))
* **scan:** tolerate the two leaked fan-out protocol literals in history ([d1f3c0b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d1f3c0b412cd6d322b23a286e9a7f81d08d3ff1b))


### Documentation

* **backlog:** close GCV-0096 and park GCV-0075 on its estate rollout ([009b3ce](https://github.com/rknightion/grafana-cloud-vending-machine/commit/009b3ce2aba0f1341d8a4ef521e391c10ea6f203))
* **backlog:** reconcile loop 19 outcomes ([ef57efc](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ef57efc8960c17e9ba93c32d7d14f9805328b993))
* **backlog:** reconcile loop 20 outcomes ([faa7617](https://github.com/rknightion/grafana-cloud-vending-machine/commit/faa76179fc0a9f06585a51a028213ffac2d57887))
* **loop:** retire the GCV-0075 route exception and record the carry trap ([2126bba](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2126bbacad87aade6442d736a96bfa2ce8e4d0f7))
* name the Task interface section ([5affb27](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5affb273b625a2f1095978e6913d91f990ec78fe))
* publish canonical agent documents ([1a1b4eb](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1a1b4ebb2b846e94d289e5cbfb8120c49522b21d))
* publish canonical agent documents ([76b726f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/76b726fdb6d2d3c36ddf36eddb7d7f07045a722c))
* publish canonical agent documents ([76677a4](https://github.com/rknightion/grafana-cloud-vending-machine/commit/76677a45351a75fef24c8bf53f2b8d929c9a2c89))
* publish canonical agent documents ([e1f252f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e1f252fb54fccf9779419e5c341715fe495a9c3e))
* publish canonical agent documents ([bf11056](https://github.com/rknightion/grafana-cloud-vending-machine/commit/bf11056a163696565c35daecaf4f13ce9d3ed83c))
* publish canonical agent documents ([463f325](https://github.com/rknightion/grafana-cloud-vending-machine/commit/463f32554fa6e73fc699da52c9f481fadf082d6d))
* publish canonical agent documents ([c7be35c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c7be35c5e697cbec84229384cd23b74d167f618e))
* publish canonical agent documents ([f8aa739](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f8aa7398d4db48be0522fe64a4437dcb7a747f07))
* publish canonical agent documents ([1ad1818](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1ad18186233696667ca65aa6124ae12fdd96cc3f))
* publish canonical agent documents ([241e882](https://github.com/rknightion/grafana-cloud-vending-machine/commit/241e8826618d9e927960c4d147f044c2b0a6722f))
* publish canonical agent documents ([b03d461](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b03d461d39fce1da07e1003ad2907eca0b8ef82f))
* publish canonical agent documents ([8d15dea](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8d15deaa9ff7a2635479954d7364d2f467c21959))
* publish canonical agent documents ([a82c310](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a82c3103e3cd95eda4e920aef93aa6275ed5e261))
* publish canonical agent documents ([cb435fe](https://github.com/rknightion/grafana-cloud-vending-machine/commit/cb435feadf08a6f03cba91886fb68aa755752a8e))
* publish canonical agent documents ([6b33a60](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6b33a603e068e6686584a4db6b797f861c128b61))
* publish canonical agent documents ([44989ac](https://github.com/rknightion/grafana-cloud-vending-machine/commit/44989ac40a1da0721834c33fadfdd9af637dfa2b))
* publish canonical agent documents ([563036c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/563036c2ab73d40abc07b88252064105f6db74ed))
* publish canonical agent documents ([5bf2a3a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5bf2a3a0425e698564f1fb3d2b8483557e6b36c3))
* publish canonical agent documents ([2e82a5c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2e82a5c525f4a2a567568bf468861d57a1eb39b1))
* publish canonical agent documents ([408f7da](https://github.com/rknightion/grafana-cloud-vending-machine/commit/408f7dae865b9f1e4dee3087add3e9638e224397))
* publish canonical agent documents ([e385b10](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e385b106db86aab486144cfaa60da19d2b4ffde3))
* publish canonical agent documents ([be1d458](https://github.com/rknightion/grafana-cloud-vending-machine/commit/be1d45879ef172312a897e5781df752cdca3578f))
* publish canonical agent documents ([1beff41](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1beff414a9dfd7e656e62cfed65fa757df9a0b9f))
* publish canonical agent documents ([5235f8f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5235f8f82b07abe67f781d874b1e5de672d8c94c))
* record accepted IRM migration design ([72608db](https://github.com/rknightion/grafana-cloud-vending-machine/commit/72608dbe8cc09c99352f6f2a86258a3ec6f5c3c4))
* record delivered IRM migration invariants ([21b6b98](https://github.com/rknightion/grafana-cloud-vending-machine/commit/21b6b98bd75ecca9c48583cb0ca6237cb206c09f))
* record hosted worktree scan validation ([07ca972](https://github.com/rknightion/grafana-cloud-vending-machine/commit/07ca9726e1a52324ba0639dccf5e7781a2a08637))
* record IRM implementation repair boundary ([0a7295d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0a7295d0a35aaa8ba4edd4821cc348b19d2e600e))


### Miscellaneous Chores

* **backlog:** file GCV-0096 for the doc-0001 public-release-scan regression ([75871a1](https://github.com/rknightion/grafana-cloud-vending-machine/commit/75871a117cde44faa81dd4329de0b20125e8f556))
* **backlog:** park GCV-0095, AC1/AC2 proven, AC3 unexercised ([33627a1](https://github.com/rknightion/grafana-cloud-vending-machine/commit/33627a10a34692766ccf4ff7c0a766963267a255))
* **deps:** update dependency ubuntu to v26 ([#53](https://github.com/rknightion/grafana-cloud-vending-machine/issues/53)) ([aec485c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/aec485cf135804da9e88db20d02f3e3b3cb9e340))
* **deps:** update docker/dockerfile:1 docker digest to 4edf897 ([#55](https://github.com/rknightion/grafana-cloud-vending-machine/issues/55)) ([0f1aba3](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0f1aba3b230483b043e3fe4d718d8ae1bb95b521))
* **deps:** update golang:1.27.1 docker digest to e0174e5 ([#54](https://github.com/rknightion/grafana-cloud-vending-machine/issues/54)) ([ee6b245](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ee6b2459974a505865388a293e6c5d2a9ca47c2c))
* **deps:** update rknightion/.github action to v1.25.0 ([#52](https://github.com/rknightion/grafana-cloud-vending-machine/issues/52)) ([97ad074](https://github.com/rknightion/grafana-cloud-vending-machine/commit/97ad074417de3a7188a4eb64b08b616cb03db1a0))
* **docs:** drop the dead [backlog] table from docs.toml ([e28da0e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e28da0ef45630e1cd712ee78239907fc9a937ff8))
* gitignore .pi/ for loop-pi runs [skip ci] ([1b22b90](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1b22b90946ee1bcaa850532e6f45df9fd1e17beb))
* stop tracking machine-local codex/ artefacts ([5fce319](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5fce3193bf3e4bcf08bd877e230db8350d0c6bff))

## [3.2.0](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v3.1.0...v3.2.0) (2026-09-24)


### Features

* render bounded cross-stack project content ([ba1475d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ba1475df2ea802a0bbec678986fba80807d5f603))


### Bug Fixes

* allow-list Argo Application source paths ([b7fb245](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b7fb2450b5b2f0782d52c3c7352222498691aa20))
* **deps:** update kubernetes and controller-runtime to v0.37.1 ([#50](https://github.com/rknightion/grafana-cloud-vending-machine/issues/50)) ([52e335d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/52e335da5ac8a1f3a695d645dd0a47ac20ef95c4))
* **deps:** update module github.com/crossplane/crossplane-runtime/v2 to v2.4.2 ([#47](https://github.com/rknightion/grafana-cloud-vending-machine/issues/47)) ([abe1801](https://github.com/rknightion/grafana-cloud-vending-machine/commit/abe1801968f68b42addb1840598261e128f2b65b))
* **deps:** update module github.com/crossplane/crossplane/apis/v2 to v2.4.2 ([#48](https://github.com/rknightion/grafana-cloud-vending-machine/issues/48)) ([3871d5d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3871d5d33734f3cfbf98c714b7771bb00bff4859))
* **docs:** serve diagram fonts locally instead of from Google Fonts ([bd3530c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/bd3530cbb271d81e63474d197612196d2bacfd6e))
* harden source and package validation ([ac465f9](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ac465f9a842089d8588259ee72ff8125ba236405))
* reap interrupted envtest processes safely ([9e1cb57](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9e1cb57fbe8b99134d7425f082076d53740abb58))


### Documentation

* add external project integration contract ([eccdd7d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/eccdd7d5e882b8261c802dc0b91f592c892ff9b5))
* **backlog:** reconcile loop 18 outcomes ([0b09557](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0b09557c5ebd35000607f82bd3ecc4039331210b))
* **backlog:** reconcile wave 17 outcomes ([7aaf633](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7aaf633438360d2984b132083236ca220272ac17))
* **backlog:** record loop 18 decisions and template gap ([6ebbc2b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6ebbc2b1316f72ddec3dd4bc620597a93b5d6ab2))
* **backlog:** record successful dependency bump ([5c88f3f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5c88f3f202d0949329426147be1fc2fa5ac293ec))
* **backlog:** settle the rotation model and the external-CR trigger boundary ([f659854](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f659854e1362a378dea60bed57c79578b1aa3bab))
* publish canonical agent documents ([62c2246](https://github.com/rknightion/grafana-cloud-vending-machine/commit/62c22466fc3a31c7fc3cf2c988e1e05d934482e5))
* publish canonical agent documents ([7615f69](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7615f692b59c3e75ff325c166844bf98ef3cb0e7))
* publish canonical agent documents ([7044a1b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7044a1bbd80a22ad65376dd78ac6dcb4d66c3317))
* publish canonical agent documents ([10cd1b5](https://github.com/rknightion/grafana-cloud-vending-machine/commit/10cd1b51a494aa3f44e220cfd46a915b74f25244))
* publish canonical agent documents ([7e48a43](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7e48a43a6f90f10927cd85956fac8c241fa7e319))
* publish canonical agent documents ([64fdeb9](https://github.com/rknightion/grafana-cloud-vending-machine/commit/64fdeb9aed86b77dcd92adf29f96f696cf98975e))
* publish canonical agent documents ([1f158b8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1f158b8dcac67b0cb0763dcf4242fd1d8845b646))


### Miscellaneous Chores

* **deps:** update gcr.io/distroless/static-debian12:nonroot docker digest to afa5c87 ([#44](https://github.com/rknightion/grafana-cloud-vending-machine/issues/44)) ([dc55e11](https://github.com/rknightion/grafana-cloud-vending-machine/commit/dc55e11c254e2ee8086f88b5f447395d3dba3081))
* **deps:** update ghcr.io/sigstore/cosign/cosign docker tag to v3.1.3 ([#46](https://github.com/rknightion/grafana-cloud-vending-machine/issues/46)) ([e0e8911](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e0e891189adf8d9bc5405a596af69adc5a69eb17))
* **deps:** update golang:1.27.1 docker digest to 3680233 ([#45](https://github.com/rknightion/grafana-cloud-vending-machine/issues/45)) ([3f8fd00](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3f8fd00f1c8b81714418c612a2594154129180d9))
* **deps:** update rknightion/.github action to v1.23.0 ([#43](https://github.com/rknightion/grafana-cloud-vending-machine/issues/43)) ([ae6a4c3](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ae6a4c3c3b45600980077ac40b5a0f7071aeaa55))
* **deps:** update rknightion/.github action to v1.24.0 ([#49](https://github.com/rknightion/grafana-cloud-vending-machine/issues/49)) ([2e91a16](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2e91a165a7f3588121d155ff6aabe86810f931a3))
* pin published vending function digest ([886887d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/886887d0315a2a6ae5182732f184cc873a5d1fa2))

## [3.1.0](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v3.0.0...v3.1.0) (2026-09-18)


### Features

* expose credential health and native telemetry ([fda11ea](https://github.com/rknightion/grafana-cloud-vending-machine/commit/fda11ea36184af9c7ebfdd1899db136738fedc4f))


### Documentation

* **backlog:** split GCV-0075 and re-open the rotation direction ([bc3e99a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/bc3e99a41e031e5c9a10b824cbc2ef21cdd9e779))
* clarify wave 15 resume boundaries ([114c7e0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/114c7e07e036047062f70585be4cd41235d7e820))
* record wave 15 evidence ([080e87c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/080e87cd26ed32d94def6c1635046d5e3bf2bf4e))


### Miscellaneous Chores

* pin published vending function ([1c13c27](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1c13c27039068f4eacede61f6664dd498cff0d9a))

## [3.0.0](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v2.0.0...v3.0.0) (2026-09-18)


### ⚠ BREAKING CHANGES

* GrafanaProvisioningRepository rejects all repository secure-value fields until vendor reference support is restored.

### Features

* add consumer profile and ordered credential decommission ([7b3598e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7b3598efa68d980947e63cc01bc233ed74cafc7a))
* refuse unsafe provider shapes and stabilize renders ([42333e1](https://github.com/rknightion/grafana-cloud-vending-machine/commit/42333e1e18b7234141a65813561be6513d53fb38))


### Bug Fixes

* compile refused-shape guard into runtime ([1658516](https://github.com/rknightion/grafana-cloud-vending-machine/commit/165851675ac8e56be1f3065c4609c12e2edef05e))
* **deps:** update module github.com/crossplane/crossplane/apis/v2 to v2.4.1 ([#38](https://github.com/rknightion/grafana-cloud-vending-machine/issues/38)) ([c0a8fae](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c0a8faeaa42eed6532f592a794859ee18da01b40))
* **deps:** update module sigs.k8s.io/controller-runtime to v0.25.1 ([#36](https://github.com/rknightion/grafana-cloud-vending-machine/issues/36)) ([04dcdef](https://github.com/rknightion/grafana-cloud-vending-machine/commit/04dcdef0bbc35418426637dec447913bc93b194b))


### Documentation

* add decommission lifecycle diagram ([cfc586f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/cfc586f92e7f0da24aa3625502a93a6bc4eb08ab))
* adopt canonical routing and bounded root rescue ([fb8c122](https://github.com/rknightion/grafana-cloud-vending-machine/commit/fb8c122aba5ea7b855afb4b46667f9610b6945cb))
* align published function digest ([9c99069](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9c990699815482572abafe32b2a3b30a1ca655f7))
* **backlog:** close wave 13 outcomes ([d6e3563](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d6e3563bbaa5217c32de5e723540177cc8f8f9ea))
* **backlog:** correct GCV-0078 deferral reasoning and split it ([9a5adfa](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9a5adfa8757c9b6376b2fb09d477984f6bba77cc))
* **backlog:** track shipping a real stack consumer profile ([b47831d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b47831ddddfd5ec10e1e699d4d8608886261becd))
* **backlog:** write tracker identifiers as shapes ([fda3566](https://github.com/rknightion/grafana-cloud-vending-machine/commit/fda3566e023040dfab86fb3cd4eab79efc6d98b1))
* close documentation audit ([e91d3fe](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e91d3fe2d7600aa1369593ddec349495014272d6))
* correct the live reconciliation findings against both estates ([44d8bef](https://github.com/rknightion/grafana-cloud-vending-machine/commit/44d8bef558d25174437d5566a17180b75e0c6c14))
* improve onboarding architecture ([cb663ef](https://github.com/rknightion/grafana-cloud-vending-machine/commit/cb663efc86e82242df9b2c80783d977ee13329d5))
* publish canonical agent documents ([8d9d465](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8d9d465922561b34619719a7942b3f576c15904b))
* publish canonical agent documents ([6163d66](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6163d6607055a40c520912df94b4707dc9ce6301))
* publish public Backlog workspace ([f910bc6](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f910bc6a11bbd374e95ef400b1195f48daef3355))
* reconcile local fan-out overrides with root resolution authority ([5af54aa](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5af54aaaca7557e1868d53367bad0908cbb76b09))
* sync approved fan-out scheduling and route verification ([d92486f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d92486ff3681aa5b362e133b118e10f47b2c7df3))
* sync cost-aware fan-out routing and prompt guidance ([d014174](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d014174e87b30ba123813cd3d760779e44d58110))
* sync fan-out async decision-only guidance ([9324eaf](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9324eaf3d7097505632f831abe6f2835bacc1160))
* sync fixed Astra low orchestration and rescue routing ([7ed1f58](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7ed1f58d3f5581b4f9d3ac366175b7655ebc1505))
* sync polling and integration contracts ([09a9064](https://github.com/rknightion/grafana-cloud-vending-machine/commit/09a90648c9861836f7cd29539e95d41e17de282d))
* sync wave orchestration and existing-root contracts ([97d7a40](https://github.com/rknightion/grafana-cloud-vending-machine/commit/97d7a407745dddaaffc8b01f1e830deb78c876fe))
* sync wave reliability and worktree contracts ([b585f40](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b585f40574f6be72b7a5282d6a4ea98556913600))
* track the pre-organization estate migration ([7f0be8b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7f0be8bcc9eec3705b8c08dbaa05fde3168ad230))
* track the Rancher project integration and the refused-vendor-shape class ([95d4e83](https://github.com/rknightion/grafana-cloud-vending-machine/commit/95d4e83344ddf3ba522498a206c8d95bbca32066))
* track the three live reconciliation failures found on both estates ([2f96868](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2f968680b76c356249b53708ba3259b7054840c7))


### Miscellaneous Chores

* **ci:** bump ghcr-cleanup reusable to v1.22.0 ([5230804](https://github.com/rknightion/grafana-cloud-vending-machine/commit/52308041d25f465e21e711add0dfcf7578f94866))
* **deps:** update rknightion/.github action to v1.21.1 ([#37](https://github.com/rknightion/grafana-cloud-vending-machine/issues/37)) ([d7368ad](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d7368ad5a43fc1871ba514e3134bca8590561e24))
* pin published function digest ([1f2af4a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1f2af4a0b37c244a799e1fe0cdfcea2fa5abd82e))
* pin published vending function ([c557240](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c5572403cd1267b1823575d7d933a1b712ca755a))
* reconcile wave 14 tracker ([d292129](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d292129409bf2fe3deb83932b6455de9724ee078))
* **reviews:** declare linked repositories for cross-repo review context ([acfa5c8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/acfa5c8e78a3e7b6f2e0ab148700690a3432660e))

## [2.0.0](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v1.0.1...v2.0.0) (2026-09-12)


### ⚠ BREAKING CHANGES

* GrafanaProvisioningRepository requests written against 1.x are refused at admission until they are restructured. The required url, branch and path fields moved off spec.repository into a block named by a new required type discriminator, which selects one of six provider shapes; sync and workflows are now required rather than supplied by the renderer; stackRef.name and repository.uid became immutable, so an update that changes either is refused; and the create form of every secure.<key> field is unrepresentable. No other request kind changes. See docs/migration-1.0.md#migrating-to-20.

### Features

* vend Git Sync provisioning end to end ([cbfdb73](https://github.com/rknightion/grafana-cloud-vending-machine/commit/cbfdb737a81dcc61dc6acf5c79f703f107f0810d))


### Bug Fixes

* quote optional test filters containing shell metacharacters ([b0a3b37](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b0a3b37a8513c49f8b9a89436d5735be8594ad30))
* vend a Git Sync connection Grafana Cloud will accept ([e65313f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e65313fd684aeb52d88bdfcae72d6aebc74dd1c9))


### Documentation

* **backlog:** a shared prerequisite parks its consumers, never the whole run ([a015fee](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a015fee68e1022fe7962a26cd8394540a580af16))
* **backlog:** GCV-0070 and GCV-0071 - the Git Sync surface is one third vendable ([b43192c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b43192c58d89a4d62c957aca2233a0da85f57eb8))
* **backlog:** GCV-0074 - the vended Git Sync connection cannot be created ([e6a7666](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e6a76660f9f2ba79ed68b2c72c11577de50aba75))
* record the 1.x to 2.0 GrafanaProvisioningRepository migration ([87844be](https://github.com/rknightion/grafana-cloud-vending-machine/commit/87844be3ac5a5cfffa74522f8e12f792e0be8034))


### Miscellaneous Chores

* close wave 11 delivery tasks ([3d789c8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3d789c8b8530fdd405155753ce1a05580d736817))
* park wave 10 on fixture provenance mismatch ([e624f16](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e624f16fb85aab10a35fdb13bbf154cf4511e3f9))
* pin published vending function ([2be1af8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2be1af8ae9f6bb48639c6baeeb604b29518ed921))
* pin published vending function ([46abc2f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/46abc2f816d9cf3bf6c1c8f90f9fca4e5be0a538))
* record provider kind mismatch ([9c5f1b7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9c5f1b731e91b7e5ca560fb988500a8bc7951628))

## [1.0.1](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v1.0.0...v1.0.1) (2026-09-11)


### Bug Fixes

* take the publication scan's customer identifiers from the environment ([f2c15ab](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f2c15ab3a6d7f4fb627eda464294443723e3ef6c))


### Documentation

* align recovery contracts and compaction evidence ([9137442](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9137442cf2dfa8275dff34d4c1c498b14b00ad58))
* **backlog:** a vended stack's claim never reaches Ready without an in-stack resource ([4c88c67](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4c88c67e3c736cbe63dd2b3840f0abbb59dff2fd))
* **backlog:** GCV-0069 - the alerting and oncall APIs cannot express an IRM chat destination ([446b3c4](https://github.com/rknightion/grafana-cloud-vending-machine/commit/446b3c43495cbe2c07f5a8f96ea79212719fe5c4))
* sync root async question policy ([c0685db](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c0685db75848b618c5c78ad5c4e926dc25d5c30f))
* sync same-session fan-out recovery contract ([43cdec0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/43cdec078489c8c0b21234adfec7297a6dfd099a))

## [1.0.0](https://github.com/rknightion/grafana-cloud-vending-machine/compare/v0.1.0...v1.0.0) (2026-09-09)


### ⚠ BREAKING CHANGES

* add governed vending surfaces and bounded token lifetimes
* add multi-organization vending and domain modules

### Features

* add consumable comprehensive reference ([3b3e4b0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3b3e4b06b77c1efb0e3569f9d347f1f7f57bd18a)), closes [#3](https://github.com/rknightion/grafana-cloud-vending-machine/issues/3)
* add governed vending surfaces and bounded token lifetimes ([2368b38](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2368b38e256ef45718bf4f5eff55f5920604f381))
* add multi-organization vending and domain modules ([1c48c7e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1c48c7e376a2671182457baeb084a30ebe0a56aa))
* add multi-organization vending seams ([e79211c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e79211c2fbdeeb4f93b55ffbf35d93b93ef69394))
* add portable Grafana Cloud vending reference ([c5b0453](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c5b0453549db8d829c95ef3dce52aef2d9549c8e))
* **ci:** add a ci-success aggregator ([f92b2da](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f92b2dadd364d0e5afa8c886cbd0d23b00e27441))
* expand SSO and access reference ([7c3a37b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7c3a37bdd4825ec326b70e0ebf90d85a78d38584))
* freeze fail-closed wave 3 vending seams ([e25ede8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e25ede82066eee7173b545882c471c109820df88))
* **function:** stage stack-local resources behind the stack they need ([e2a660f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e2a660f8a6be4abda53d07a110b6d4321001113e))
* harden stack lifecycle and access staging ([659861f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/659861f8ed01a199d8167608067b78527a7a19cb))
* provision the pinned envtest assets locally ([3380150](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3380150d8db42e717049f891f234c0930dcf7e4d))
* support authorized cross-cluster stack consumption ([15b4df5](https://github.com/rknightion/grafana-cloud-vending-machine/commit/15b4df59f51391b1f492110276211d0b929c4c9d))
* vend alert routing, on-call and bounded cloud product surfaces ([c321631](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c3216315be49d1059c1086e9feb8ca3fa62f9a89))
* vend bounded opt-in Asserts configurations ([0d48499](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0d484998adaf9d30181a27f9606bf042eefe6fe2))


### Bug Fixes

* author is Rob Knight, not Rob Knighton ([9816b7f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9816b7fba74e1eb1599e25e1d3ae103f8508fe63))
* **ci:** narrow the publication scan to real environment identity ([df56993](https://github.com/rknightion/grafana-cloud-vending-machine/commit/df569934fa280307173b084197bd6d5b413064bb))
* close wave 6 review findings ([d1713e7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d1713e78d0969ad58569e9d207a6ecf5c8dbedd3))
* correct the documented function digest and gate it ([7cbf10e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7cbf10e04855f35c1ab069fb6b141de34c6b58fa))
* **deps:** move k8s.io/api and controller-runtime together, and group them ([85c4344](https://github.com/rknightion/grafana-cloud-vending-machine/commit/85c4344a5146eea98b4bfa9fb1c110858cd1f152))
* **deps:** move the function package pin to the signed security build ([8b602cc](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8b602cc092c102493d35f5341288e754d293acdd))
* **deps:** update module github.com/crossplane/crossplane-runtime/v2 to v2.4.0 ([#30](https://github.com/rknightion/grafana-cloud-vending-machine/issues/30)) ([302c90a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/302c90a08ddf050aadcfc9b429dff490a908fdd3))
* **deps:** update module github.com/crossplane/crossplane/apis/v2 to v2.4.0 ([#9](https://github.com/rknightion/grafana-cloud-vending-machine/issues/9)) ([6294c24](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6294c248458d7e7590c5844607c8525ddd967c71))
* harden child adoption contracts ([fcd3bc5](https://github.com/rknightion/grafana-cloud-vending-machine/commit/fcd3bc5b57b178b0d62fd97f93509229506cf318)), closes [#4](https://github.com/rknightion/grafana-cloud-vending-machine/issues/4)
* make minimal catalog consumable ([7f57a56](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7f57a5609d5203ca05ce96520a840cdc99ad3a50)), closes [#3](https://github.com/rknightion/grafana-cloud-vending-machine/issues/3)
* pin wave 7 function package ([efb82fc](https://github.com/rknightion/grafana-cloud-vending-machine/commit/efb82fcf4a209a51d2fc64c9119edb2357909927))
* **platform:** stop pinning the runtime ServiceAccount names ([3e286de](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3e286dee6d49ea94413d3ec1e9447d9c950daebb))
* prevent public documentation drift ([5e6c0c2](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5e6c0c259726c88158af71e0fc8a9e7f0cb31a4c))
* render every catalog directory in the gate, not a hand-kept list ([28b4832](https://github.com/rknightion/grafana-cloud-vending-machine/commit/28b4832de3bfafd5e3c0faa3a2bff31dc4bffbad))
* repair admission preconditions before wave 5 ([4d70189](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4d701896969cb26c3d697a0357d6da701ecaa4cf))
* **scan:** allow the shared CI tooling and runner-pool references ([52654c7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/52654c7bf1180c0492a9a877f5dc6f71a47ab6d8))


### Documentation

* **agents:** grafana-cloud-vending-machine to AGENTS.md standard ([fbe2aa6](https://github.com/rknightion/grafana-cloud-vending-machine/commit/fbe2aa6ca6991f4a5378c446ae9e543f44d972d9))
* **backlog:** a consumer cluster cannot mint against a stack it did not vend ([d9ff94e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d9ff94e3c742856e53fdd234b80703f9a4d5635c))
* **backlog:** complete Go 1.27 upgrade ([daee800](https://github.com/rknightion/grafana-cloud-vending-machine/commit/daee8005692319a6303eaa5e8fd49bf32cebd056))
* **backlog:** complete justfile migration ([1b16200](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1b162003ec234d111b8f5f59e33d1c12d7978ac9))
* **backlog:** correct the recorded asserts vending coverage to zero ([59b4b14](https://github.com/rknightion/grafana-cloud-vending-machine/commit/59b4b149f7235ac4d1f8c96fbcaea10f5751d9e1))
* **backlog:** open the family-derivation blind spot wave 8 left unnamed ([90094fd](https://github.com/rknightion/grafana-cloud-vending-machine/commit/90094fdc1bfe32666e37d816ecc0bc993a2323e7))
* **backlog:** open the prose inventory drift GCV-0057 did not cover ([4de03fb](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4de03fbabfcb0145d6d0f6695860feaa1554ff96))
* **backlog:** record acceptance evidence for GCV-0064 to GCV-0067 ([ec57913](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ec579134cbb7c96169e2a3adf54bec04b174d959))
* **backlog:** record that the motivating migration did not exercise GCV-0061 ([c8d6cae](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c8d6caee2d0f97343fc53753fec993a5d9bdd5c5))
* **backlog:** sync fan-out protocol — CodeRabbit review gate ([1989590](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1989590aa3566b9a770b476360a6e3ef9de73da1))
* **backlog:** sync fan-out protocol — success criteria vs write authority ([ae7603f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ae7603f279ed21525286ced2471363e072fe0524))
* close all nine wave 3 tasks with delivery evidence ([6bf671b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6bf671b4cf9c1540c07096108e0b9c7cea873498))
* close the SCIM lifecycle question and open the coverage queue ([b7be8a0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b7be8a045d33ee64401f939fe9af0676507e0878))
* correct the measured provider pin reference count ([867700b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/867700b6dc0ec64c5c937924c4ac02f0b335c7b9))
* finalize wave 9 acceptance evidence ([81051ca](https://github.com/rknightion/grafana-cloud-vending-machine/commit/81051ca77548449550ffa40add213d172609ef55))
* open GCV-0041 for the hosted admission-gate prerequisite ([f6c5bdb](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f6c5bdbbe2428f011bcc4978d767fc0dc2d02356))
* open the wave 4 queue as GCV-0034 to GCV-0039 ([1de3dd8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1de3dd809dde57c12da431184c0213a28b2b6073))
* open the wave 5 queue and record the granted schema authority ([da53a75](https://github.com/rknightion/grafana-cloud-vending-machine/commit/da53a757376a41e1c39ecf3288d4541a7670dfca))
* point the issue index at the archive now the issues are gone ([0870ce8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0870ce8c2bef1e2d295c751bfe8513885f6516e5))
* publish a documentation site and join the m7kni.io fleet ([a9ab075](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a9ab0756e07b6a68c346f25daff5b36cf2ed699e))
* re-import fan-out protocol (context-cost rules) ([6fe0563](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6fe05634c90788505b35053d651ead6c7bd1f17b))
* re-import the fan-out protocol at c1e6cb0 ([c74e8a7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c74e8a75c2d0fcdc89afe3ec1ea5a988eb25cbda))
* re-render the fan-out protocol from agent-docs ([a937ef0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a937ef01aec9fad589b538c22b632bb1eb63ff63))
* re-render the fan-out protocol from agent-docs 711db6c ([0baa42d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0baa42de30005ceeabf269a1a40a97df41572f86))
* re-render the fan-out protocol from agent-docs b0d76d8 ([a4bd019](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a4bd019802e4ebea2daeac3636c257738f6c5bfc))
* reconcile wave 4 delivery and admission parks ([4f947d0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/4f947d0c7d94aa8d115c1467922bcb201b93ec6a))
* record admission parks and retire README serialization ([5c482ff](https://github.com/rknightion/grafana-cloud-vending-machine/commit/5c482ffcf2100714cfe1c3751733d805a501489a))
* record the provisioned release-please broker consumer on GCV-0033 ([ee33f65](https://github.com/rknightion/grafana-cloud-vending-machine/commit/ee33f650f8b8ef4a2d6d3ac6d225e4f7630af914))
* record wave 5 admission outcomes ([3c4579a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3c4579a509b5be302dc97560bf1773cfc438b098))
* retire source-held credentials, and settle the live-proof boundary ([12fedd6](https://github.com/rknightion/grafana-cloud-vending-machine/commit/12fedd6b6c33e1128585158922b5ebb499715d71))
* separate enabled requests from examples ([c478b9f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c478b9f57f002aa0c834839d531df8d9bdb07415))
* settle synthetic monitoring boundaries ([b1ceaa3](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b1ceaa36d63dc8b449215b9b362103d7da9b1dbf))
* state Kubernetes admission prerequisites ([b998937](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b998937b1af2ccaf852bc677602b813dcce850d4))
* sync agent-docs, a wave's launch message is a file not a chat block ([69134ef](https://github.com/rknightion/grafana-cloud-vending-machine/commit/69134ef44395cbfcc5d6a5129e21aaaebdff3af8))
* sync Astra routing and default wave reports to files ([2118389](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2118389c3dec2080bec48e06ddadd0d748bfda3b))
* sync authorised Astra root judgement ([e478c5e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e478c5e20ee206ccddaaebe68dc091adcca80c4b))
* sync authorised Astra root judgement ([f4b3bc9](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f4b3bc9b1a375295580f2cd7cb0602071c533f2c))
* sync fan-out protocol from agent-docs ad7abd2 ([cae40d8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/cae40d82f6a22f3459d546d7925034e80b167150))
* sync fan-out protocol, delegated root authority for unattended runs ([34d1299](https://github.com/rknightion/grafana-cloud-vending-machine/commit/34d12990b2173a5e1e79b01b8db07ede90080c94))
* sync fan-out protocol, explicit add does not bound the commit ([9af868e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9af868e2b574bb13da11fbf81d81407593cb8366))
* sync nineteen-worker Codex fan-out guidance ([a633b63](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a633b63330d446117462e638574a5ac1308d7b3f))
* sync optional Astra fan-out routing and run contracts ([a0851df](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a0851df40d8205ae44fea4b0404be0b2fcefad41))
* sync wave-root stage authority and lab-Mac GUI gate ([819e1c2](https://github.com/rknightion/grafana-cloud-vending-machine/commit/819e1c27c84db396776f46bf532b7534520e2388))
* track multi-org vending, release tooling and the wave-1 conventions ([42f6a0b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/42f6a0bf052ddeeb9384088718039ce6ef5c7dee))
* **tracker:** align canonical fan-out protocol ([16d9fb5](https://github.com/rknightion/grafana-cloud-vending-machine/commit/16d9fb5b9ae0eee14101980f35eb99d1628d1d84))
* **tracker:** close GCV-0002, runtime ServiceAccount names unpinned ([b1656e7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b1656e75d463f9a52ae6ea7c87a051009a3a6518))
* **tracker:** close GCV-0003 through GCV-0005, log GCV-0006 through GCV-0009 ([3909d37](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3909d37a4bfe21324bb31840eceb3fbc55f79a35))
* **tracker:** close GCV-0006 through GCV-0009 ([a461965](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a461965b6a3ae57af5c3998fdef1fe17d6a7b3f1))
* **tracker:** close GCV-0010 with the completing commit and validation run ([60933d7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/60933d76cb3e8c841c332b2a694d5204d0af9f0a))
* **tracker:** correct the canonical owner in the rendered header ([76f44f5](https://github.com/rknightion/grafana-cloud-vending-machine/commit/76f44f5513534a05e29e167444c9e5d8ef804e8a))
* **tracker:** normalise the closed-issues doc title ([6d51580](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6d515805cb69955705d349ae2c22c3daea603766))
* **tracker:** open the API expansion queue as GCV-0010 to GCV-0029 ([b683d02](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b683d02f562491f312605775016b4c61376d1fab))
* **tracker:** re-import the fan-out protocol from canonical ([7bfb09b](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7bfb09b4330e658d2f4968aa4741473b9a1fc4ae))
* **tracker:** record the Adaptive Metrics provider feasibility findings on GCV-0029 ([bfa9d59](https://github.com/rknightion/grafana-cloud-vending-machine/commit/bfa9d59a8aebcf7569bc15a6781e0d14efb3dd9e))
* **tracker:** render agent documents from the canonical source ([e9a9af8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e9a9af821147e31d12ae2f972875d9083ac817ab))


### Miscellaneous Chores

* align CodeRabbit review configuration ([a2637a3](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a2637a3f721401ff955f29a93d46370a7f0ac745))
* **backlog:** add GCV-0031 — migrate the repo task surface to just ([6fe69e5](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6fe69e5595b1bdbaef2ac114a3b5b9ef90b92026))
* **backlog:** close the measured explicit-null admission boundary ([b6745e1](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b6745e1f03251d33255aee0965292ce5af6a8b1f))
* **backlog:** close the package reconciliation and correct the SCIM mechanism ([e1acf70](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e1acf700ec55cc445b9dbaa19095457f65c7d185))
* **backlog:** close wave 7 consolidation ([6abab1a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6abab1a7c5d7686f0ef103cad0b60f195d73b4b1))
* **backlog:** open the wave 7 consolidation queue ([36826f8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/36826f8e015a86e762f2d1b6fdee8d8c3f72323f))
* **backlog:** ratify ci as the sanctioned superset of check ([e7d6984](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e7d69846081e6b6b068c9794bba27a9334cbc8a5))
* **backlog:** reconcile wave 6 evidence and precise partial outcomes ([85d1241](https://github.com/rknightion/grafana-cloud-vending-machine/commit/85d1241643e9d06ece85e87ad89e191d23604dd8))
* **backlog:** record package publication boundary ([2a6e3b2](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2a6e3b20c199c02b978a23c4be942bc163eca688))
* **backlog:** track function package reconciliation ([a4d4ecb](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a4d4ecbe79da088cdd70a4800661ac19c1d8a2f5))
* **backlog:** wire the fleet migration ordering into this task ([38f91c8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/38f91c863eec6d746be132757f03355b55545d2c))
* **deps:** update dependency go to v1.27.0 ([#7](https://github.com/rknightion/grafana-cloud-vending-machine/issues/7)) ([6f56932](https://github.com/rknightion/grafana-cloud-vending-machine/commit/6f56932f76d2f60c605ea5b5266ff172fee0ac89))
* **deps:** update dependency go to v1.27.1 ([#25](https://github.com/rknightion/grafana-cloud-vending-machine/issues/25)) ([c770afa](https://github.com/rknightion/grafana-cloud-vending-machine/commit/c770afa8922af33c8300c09d6cea1292006aa714))
* **deps:** update docker/dockerfile:1 docker digest to ecfaec9 ([#5](https://github.com/rknightion/grafana-cloud-vending-machine/issues/5)) ([12fa8aa](https://github.com/rknightion/grafana-cloud-vending-machine/commit/12fa8aa21bb0a1db8472e6d5273e7a0b425013bc))
* **deps:** update extractions/setup-just action to v4 ([#14](https://github.com/rknightion/grafana-cloud-vending-machine/issues/14)) ([0b3f4e1](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0b3f4e1cfc99f21e76ab1c818d8c6d35e9db4081))
* **deps:** update golang docker tag to v1.27.0 ([#8](https://github.com/rknightion/grafana-cloud-vending-machine/issues/8)) ([57ebe81](https://github.com/rknightion/grafana-cloud-vending-machine/commit/57ebe811aa7b5c7dc9885ac142347ba4c0d860a6))
* **deps:** update golang docker tag to v1.27.1 ([#26](https://github.com/rknightion/grafana-cloud-vending-machine/issues/26)) ([8a77573](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8a7757352bdc98f2bdff85cd0252d61a417281a2))
* **deps:** update golang:1.27.0 docker digest to 0ecdc2a ([#12](https://github.com/rknightion/grafana-cloud-vending-machine/issues/12)) ([8c56497](https://github.com/rknightion/grafana-cloud-vending-machine/commit/8c56497717ce0873b6e89e5ae461a91a2530e87e))
* **deps:** update golang:1.27.0 docker digest to 4013ae0 ([#22](https://github.com/rknightion/grafana-cloud-vending-machine/issues/22)) ([31b787a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/31b787a135bbd4b4e9e3b2be6090d23e1092f0f4))
* **deps:** update module github.com/crossplane/crossplane-runtime/v2 to v2.3.3 [security] ([#13](https://github.com/rknightion/grafana-cloud-vending-machine/issues/13)) ([f748184](https://github.com/rknightion/grafana-cloud-vending-machine/commit/f748184f43f8e4ada52e6ab44636eeeb3565a8ed))
* **deps:** update module google.golang.org/grpc to v1.83.1 [security] ([#24](https://github.com/rknightion/grafana-cloud-vending-machine/issues/24)) ([dd8e23d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/dd8e23d44899cf5ff665656d2ffa4c22e782c13c))
* **deps:** update module google.golang.org/grpc to v1.83.2 [security] ([#31](https://github.com/rknightion/grafana-cloud-vending-machine/issues/31)) ([629c39c](https://github.com/rknightion/grafana-cloud-vending-machine/commit/629c39c2b42e6294df0bdc3c59442846940779f0))
* **deps:** update rknightion/.github action to v1.10.0 ([#15](https://github.com/rknightion/grafana-cloud-vending-machine/issues/15)) ([7ec38d0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/7ec38d0d396f55eea025e07b87df702ad5bf2db8))
* **deps:** update rknightion/.github action to v1.11.0 ([#16](https://github.com/rknightion/grafana-cloud-vending-machine/issues/16)) ([14b55eb](https://github.com/rknightion/grafana-cloud-vending-machine/commit/14b55ebe7bb0de1e75b1c43575a65b8e567bda7a))
* **deps:** update rknightion/.github action to v1.13.0 ([#17](https://github.com/rknightion/grafana-cloud-vending-machine/issues/17)) ([db0d0b0](https://github.com/rknightion/grafana-cloud-vending-machine/commit/db0d0b04b5a278c48f14d9b3aec2594b80557075))
* **deps:** update rknightion/.github action to v1.15.0 ([#18](https://github.com/rknightion/grafana-cloud-vending-machine/issues/18)) ([255b6e7](https://github.com/rknightion/grafana-cloud-vending-machine/commit/255b6e79a3bdeb064191b2dd3ca8f58590cf6fec))
* **deps:** update rknightion/.github action to v1.15.1 ([#19](https://github.com/rknightion/grafana-cloud-vending-machine/issues/19)) ([de97c7e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/de97c7eb82879ed8873cd9677d6f8296a612b2fb))
* **deps:** update rknightion/.github action to v1.17.0 ([#20](https://github.com/rknightion/grafana-cloud-vending-machine/issues/20)) ([df87608](https://github.com/rknightion/grafana-cloud-vending-machine/commit/df87608a3b40ff29642e21e43df94c9dffda2493))
* **deps:** update rknightion/.github action to v1.17.1 ([#21](https://github.com/rknightion/grafana-cloud-vending-machine/issues/21)) ([0d19db3](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0d19db3d86bc6a80588b154275f7e8f8338d1885))
* **deps:** update rknightion/.github action to v1.18.0 ([#23](https://github.com/rknightion/grafana-cloud-vending-machine/issues/23)) ([1cfbc94](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1cfbc9432cf53f05171424f013451ff50ae23fc1))
* **deps:** update rknightion/.github action to v1.20.0 ([#27](https://github.com/rknightion/grafana-cloud-vending-machine/issues/27)) ([a09f5b3](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a09f5b31d3a5c4944fb272ac67b3d5eb4ed0a16a))
* **deps:** update rknightion/.github action to v1.21.0 ([#28](https://github.com/rknightion/grafana-cloud-vending-machine/issues/28)) ([e5181a5](https://github.com/rknightion/grafana-cloud-vending-machine/commit/e5181a5ad5604ae686068b49cfb84f0e54c63b8a))
* drop the per-repo Backlog.md guard, now global in the agent config ([0d485ac](https://github.com/rknightion/grafana-cloud-vending-machine/commit/0d485ac0c36dc2828959e2bd3e92f14560d8ce8c))
* finalize wave 2 tasks ([27731ef](https://github.com/rknightion/grafana-cloud-vending-machine/commit/27731ef6ac21378f1ce88316229630599c11136f))
* **function:** pin lifecycle package digest ([d8d8ee9](https://github.com/rknightion/grafana-cloud-vending-machine/commit/d8d8ee9d90d714249178e468f908721e805a6af8))
* **function:** pin the staged-render package digest ([9a2b73d](https://github.com/rknightion/grafana-cloud-vending-machine/commit/9a2b73d031313a556bd5a3fea68127d8b47358fe))
* gitignore the codex agent scratch directory ([a8f6b12](https://github.com/rknightion/grafana-cloud-vending-machine/commit/a8f6b1225155970c13482ddeb381efbfc3edee52))
* migrate work tracking to Backlog.md ([2f4d69a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/2f4d69a0a5bdb6d13386955e8e797ff8754a24e9))
* park wave 1 after route verification stop ([bf90f9a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/bf90f9a4e4adc1c5cd841d785b51ed0c2b227d92))
* pin comprehensive reference function ([3fd7a04](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3fd7a0447f1bb194a0183d7404c996d8568bafe7)), closes [#1](https://github.com/rknightion/grafana-cloud-vending-machine/issues/1)
* pin hardened vending function ([63e2eab](https://github.com/rknightion/grafana-cloud-vending-machine/commit/63e2eabe4494b7bd88dce97f60498f6e82900fcf)), closes [#4](https://github.com/rknightion/grafana-cloud-vending-machine/issues/4)
* pin signed vending function package ([b51fe2f](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b51fe2f8ba39ed3b85273f75fff3c7cb61ed61fe))
* pin signed wave 3 vending function ([bec9551](https://github.com/rknightion/grafana-cloud-vending-machine/commit/bec9551c3c2abb009a4a50412b33efe47b07520c))
* pin the published vending function ([83f81af](https://github.com/rknightion/grafana-cloud-vending-machine/commit/83f81afee7526fd6e7c4ec0a47675774d00036b8))
* pin the verified Asserts function package ([3faf9a8](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3faf9a8b02a92d3777f42753c212e2bed346cf7f))
* pin the verified wave 6 function package ([187b03e](https://github.com/rknightion/grafana-cloud-vending-machine/commit/187b03ea40ee32fcea890e40c138f00a8c73bd5f))
* pin verified cross-cluster consumer function ([3314fb9](https://github.com/rknightion/grafana-cloud-vending-machine/commit/3314fb91bed68f4a4d3fe48b5c469a45a270f85a))
* record wave 8 acceptance evidence ([88b26f3](https://github.com/rknightion/grafana-cloud-vending-machine/commit/88b26f392150d6395294077a31eed2d497f28c92))
* **tracker:** close GCV-0001, publication scan narrowed and CI unblocked ([b40a3a1](https://github.com/rknightion/grafana-cloud-vending-machine/commit/b40a3a1c7226be07a2a67003629736a45b66ce2b))


### Build System

* migrate task surface to just ([1a07424](https://github.com/rknightion/grafana-cloud-vending-machine/commit/1a07424ad5d36c715f28b8c7610bf96dae240b9e))
* pin the provider to the main build carrying full resource parity ([66e415a](https://github.com/rknightion/grafana-cloud-vending-machine/commit/66e415a07b5282869fef5a1f8d0acc3e6a331748))
* upgrade to Go 1.27 ([092f1ca](https://github.com/rknightion/grafana-cloud-vending-machine/commit/092f1ca2fe0c4f522fba4f06a65d473e023a402b))
