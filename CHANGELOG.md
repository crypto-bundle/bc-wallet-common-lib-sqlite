# Change Log

## [v0.0.3] - 27.12.2026
### Changed
* Migrated the linting configuration to golangci-lint v2
* Aligned the linting configuration Go version with the module toolchain

## [v0.0.2] - 27.12.2026
### Changed
* Added support of Go 1.27.5

## [v0.0.1] - 09.06.2025
### Added
* Repository initial - cloned and modified from [lib-postgres](https://github.com/crypto-bundle/bc-wallet-common-lib-postgres)
  * Added SQLite connection wrapper
  * Added common SQLite config
  * Added support of last version of lib-errors/lib-tinyerrors
  * Added internal error formatter service
    * Added default error formatter
    * Added flow of replacement default formatter by external from application level 