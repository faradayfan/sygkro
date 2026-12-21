# Changelog

## [0.7.1](https://github.com/faradayfan/sygkro/compare/v0.7.0...v0.7.1) (2026-12-21)


### Bug Fixes

* **deps:** update module github.com/go-git/go-git/v5 to v5.19.4 ([f396104](https://github.com/faradayfan/sygkro/commit/f39610418afcde84f0734c040f92dc7d0bdbae22))
* **deps:** update module golang.org/x/net to v0.64.0 [security] ([841c338](https://github.com/faradayfan/sygkro/commit/841c338cbe3b1ea294c1b739eab8af2443d5c733))

## [0.7.0](https://github.com/faradayfan/sygkro/compare/v0.6.0...v0.7.0) (2026-12-10)


### Features

* follow template version tags with --version-range ([e0600b7](https://github.com/faradayfan/sygkro/commit/e0600b70559b8395aa68be2a0e499d29191704e3))

## [0.6.0](https://github.com/faradayfan/sygkro/compare/v0.5.0...v0.6.0) (2026-12-10)


### Features

* add --directory for repositories that hold several templates ([1228e09](https://github.com/faradayfan/sygkro/commit/1228e09277150e11ad2da2a9a6b0846298954c09))
* add sync --input, keep the template's copy on binary conflicts, remove backfill stub ([db4d28d](https://github.com/faradayfan/sygkro/commit/db4d28d52b712d42a00ca0204bef0b26eb89b53f))

## [0.5.0](https://github.com/faradayfan/sygkro/compare/v0.4.4...v0.5.0) (2026-12-10)


### Features

* mark sync conflicts in the file, handle binary files, add --input ([4d8b596](https://github.com/faradayfan/sygkro/commit/4d8b596791bd602bdaf302a325082b478bf3aa25))


### Bug Fixes

* clone local git templates and add scenario test harness ([2caf90b](https://github.com/faradayfan/sygkro/commit/2caf90bb0b628ebef19ac4623b3e323a92ead4a6))
* update vulnerable dependencies and move to Go 1.27.5 ([ddfcb05](https://github.com/faradayfan/sygkro/commit/ddfcb051be68245c733c01d84fa68a035115f17a))

## [0.4.4](https://github.com/faradayfan/sygkro/compare/v0.4.3...v0.4.4) (2026-02-08)


### Bug Fixes

* pipeline fix ([cdf9fca](https://github.com/faradayfan/sygkro/commit/cdf9fcac3a290c39af9e402a40d34c443b30216b))

## [0.4.3](https://github.com/faradayfan/sygkro/compare/v0.4.2...v0.4.3) (2026-02-08)


### Bug Fixes

* fix int tests, release binaries ([b2e40d7](https://github.com/faradayfan/sygkro/commit/b2e40d7e445a1885e65cadeb8854c488f77533f0))

## [0.4.2](https://github.com/faradayfan/sygkro/compare/v0.4.1...v0.4.2) (2026-02-07)


### Bug Fixes

* bump github.com/spf13/cobra from 1.10.1 to 1.10.2 ([726b47d](https://github.com/faradayfan/sygkro/commit/726b47dda25532063a6586e84f20268b583e8f26))
* fixing 3 way merge issue ([4ac93e4](https://github.com/faradayfan/sygkro/commit/4ac93e4bbf21d0c81b3b561245e170a3c809f46c))
* updating checkout action ([a2fe5d1](https://github.com/faradayfan/sygkro/commit/a2fe5d112e008525d838c8c31d22104a41b4f0d8))
* updating dependencies ([903eba9](https://github.com/faradayfan/sygkro/commit/903eba91d4fa8092581b7c01a64c37c6589d3964))

## [0.4.1](https://github.com/faradayfan/sygkro/compare/v0.4.0...v0.4.1) (2025-11-08)


### Bug Fixes

* bump actions/checkout from 4 to 5 ([1d887c5](https://github.com/faradayfan/sygkro/commit/1d887c56acfc7d9f48c5913b8444fe5543b714e8))
* updating dependencies ([bf82952](https://github.com/faradayfan/sygkro/commit/bf829526e8d5db04dc6e44cbf97ef73f4223f4b5))

## [0.4.0](https://github.com/faradayfan/sygkro/compare/v0.3.0...v0.4.0) (2025-11-08)


### Features

* adding root command and version ([1406336](https://github.com/faradayfan/sygkro/commit/140633685ee41ffdfd04157c82a703cab5e0e4fc))
* adding support for conditional rendering ([c9d4d40](https://github.com/faradayfan/sygkro/commit/c9d4d409927cf5a54c84981b83dd237eb04e07bc))
* adding sync command wip ([f397011](https://github.com/faradayfan/sygkro/commit/f397011ffaa6a62fd5353f1284caf158e55e6fef))
* basic templating engine ([5d3734d](https://github.com/faradayfan/sygkro/commit/5d3734da4a670aa3c469e2c563832fef9568c087))
* filling out the project link command ([394991e](https://github.com/faradayfan/sygkro/commit/394991e92a073a7fe2a81ec0e66b7659236dcc7a))
* git based template support (branch, tag, commit) ([5e2e795](https://github.com/faradayfan/sygkro/commit/5e2e795210520e4b61c4e086af4c39c446000ddc))
* project diff command ([45609cb](https://github.com/faradayfan/sygkro/commit/45609cb73d1217c024d2424bf3506880ad7c5c19))
* project setup ([30b048f](https://github.com/faradayfan/sygkro/commit/30b048f05c29ab6cfc07dcf648d86fc2c8686247))
* project sync command ([a05ac5e](https://github.com/faradayfan/sygkro/commit/a05ac5e163b1ee519b709158bb0d6594fd960f8f))
* stubbing out commands ([55de32c](https://github.com/faradayfan/sygkro/commit/55de32c4e9c7ad274a7230f4f7b82eb76f4f0ed3))
* v0.4.0 release ([eed6a79](https://github.com/faradayfan/sygkro/commit/eed6a79b5c41f82b3edac56880679ce1b043b36b))


### Bug Fixes

* bug when using tag for git-ref ([4208717](https://github.com/faradayfan/sygkro/commit/420871779b80645da53f300f7dd55bf5c9539e7d))
* fixed bug with templateRef type determination ([b2c93a4](https://github.com/faradayfan/sygkro/commit/b2c93a4eaebb5050a3abf20c1de85964f7758b37))
* fixing release please ([2dead61](https://github.com/faradayfan/sygkro/commit/2dead61e9ab0bed65cf9ea177908e2379426cfc5))

## [0.3.0-alpha.3](https://github.com/faradayfan/sygkro/compare/v0.3.0-alpha.2...v0.3.0-alpha.3) (2025-11-08)


### Features

* filling out the project link command ([394991e](https://github.com/faradayfan/sygkro/commit/394991e92a073a7fe2a81ec0e66b7659236dcc7a))

## [0.3.0-alpha.2](https://github.com/faradayfan/sygkro/compare/v0.3.0-alpha.1...v0.3.0-alpha.2) (2025-11-07)


### Bug Fixes

* fixed bug with templateRef type determination ([b2c93a4](https://github.com/faradayfan/sygkro/commit/b2c93a4eaebb5050a3abf20c1de85964f7758b37))

## [0.3.0-alpha.1](https://github.com/faradayfan/sygkro/compare/v0.3.0-alpha...v0.3.0-alpha.1) (2025-04-05)


### Features

* adding sync command wip ([f397011](https://github.com/faradayfan/sygkro/commit/f397011ffaa6a62fd5353f1284caf158e55e6fef))

## [0.3.0-alpha](https://github.com/faradayfan/sygkro/compare/v0.2.1-alpha...v0.3.0-alpha) (2025-04-05)


### Features

* adding support for conditional rendering ([c9d4d40](https://github.com/faradayfan/sygkro/commit/c9d4d409927cf5a54c84981b83dd237eb04e07bc))
* basic templating engine ([5d3734d](https://github.com/faradayfan/sygkro/commit/5d3734da4a670aa3c469e2c563832fef9568c087))
* git based template support (branch, tag, commit) ([5e2e795](https://github.com/faradayfan/sygkro/commit/5e2e795210520e4b61c4e086af4c39c446000ddc))
* project diff command ([45609cb](https://github.com/faradayfan/sygkro/commit/45609cb73d1217c024d2424bf3506880ad7c5c19))
* project sync command ([a05ac5e](https://github.com/faradayfan/sygkro/commit/a05ac5e163b1ee519b709158bb0d6594fd960f8f))
* stubbing out commands ([55de32c](https://github.com/faradayfan/sygkro/commit/55de32c4e9c7ad274a7230f4f7b82eb76f4f0ed3))


### Bug Fixes

* bug when using tag for git-ref ([4208717](https://github.com/faradayfan/sygkro/commit/420871779b80645da53f300f7dd55bf5c9539e7d))

## [0.2.1-alpha](https://github.com/faradayfan/sygkro/compare/v0.2.0...v0.2.1-alpha) (2025-03-29)


### Bug Fixes

* fixing release please ([2dead61](https://github.com/faradayfan/sygkro/commit/2dead61e9ab0bed65cf9ea177908e2379426cfc5))

## [0.2.0](https://github.com/faradayfan/sygkro/compare/v0.1.0...v0.2.0) (2025-03-29)


### Features

* adding root command and version ([1406336](https://github.com/faradayfan/sygkro/commit/140633685ee41ffdfd04157c82a703cab5e0e4fc))

## [0.1.0](https://github.com/faradayfan/sygkro/compare/v0.0.1...v0.1.0) (2025-03-29)


### Features

* project setup ([30b048f](https://github.com/faradayfan/sygkro/commit/30b048f05c29ab6cfc07dcf648d86fc2c8686247))
