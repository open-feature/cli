# Changelog

## [0.4.2](https://github.com/open-feature/cli/compare/v0.4.1...v0.4.2) (2026-12-17)


### 🐛 Bug Fixes

* ensure generated flag manifest ends with a final newline ([#246](https://github.com/open-feature/cli/issues/246)) ([c2688a7](https://github.com/open-feature/cli/commit/c2688a76c2daee82cc00be9fa46b41259f688391))


### 🧹 Chore

* bump Go to 1.26.4 and centralize CLI build in integration tests ([#251](https://github.com/open-feature/cli/issues/251)) ([5af5baa](https://github.com/open-feature/cli/commit/5af5baa5c0a1f1b35f8a186b84195c3178ae3f61))
* **deps:** replace google-github-actions/release-please-action action with googleapis/release-please-action v3 ([#245](https://github.com/open-feature/cli/issues/245)) ([d29afd8](https://github.com/open-feature/cli/commit/d29afd886a096b422333c5c69cd164fa07eada87))
* **deps:** update actions/checkout action to v4.4.0 ([#261](https://github.com/open-feature/cli/issues/261)) ([56098cb](https://github.com/open-feature/cli/commit/56098cb72e750414cabdfa19d5f194f93423737a))
* **deps:** update actions/setup-go action to v5.6.0 ([#262](https://github.com/open-feature/cli/issues/262)) ([15aaf8f](https://github.com/open-feature/cli/commit/15aaf8f9ca69c8b6ba08e844209811cff20feac3))
* **deps:** update alpine docker tag to v3.24 ([#280](https://github.com/open-feature/cli/issues/280)) ([286e176](https://github.com/open-feature/cli/commit/286e176874c32fe962a4dfa3decd3766cd023458))
* **deps:** update amannn/action-semantic-pull-request action to v5.5.3 ([#263](https://github.com/open-feature/cli/issues/263)) ([e23247d](https://github.com/open-feature/cli/commit/e23247d3d59afec35f2ab915b66c72b035dc9ec4))
* **deps:** update dagger/dagger-for-github action to v7.0.6 ([#257](https://github.com/open-feature/cli/issues/257)) ([406b628](https://github.com/open-feature/cli/commit/406b628d87d821cbab0bcf43a944700b1faa9dc7))
* **deps:** update dependency golangci/golangci-lint to v2.13.2 ([#264](https://github.com/open-feature/cli/issues/264)) ([fd6a28f](https://github.com/open-feature/cli/commit/fd6a28fb660c0d7d4855ae572e12c52bdc781486))
* **deps:** update dependency golangci/golangci-lint to v2.14.0 ([#281](https://github.com/open-feature/cli/issues/281)) ([8aea216](https://github.com/open-feature/cli/commit/8aea21636a512183e1d1ac1ce37d998ffe20fb0a))
* **deps:** update dependency microsoft.extensions.dependencyinjection to 9.0.20 ([#258](https://github.com/open-feature/cli/issues/258)) ([0359064](https://github.com/open-feature/cli/commit/03590647ea396127abe3f4a29be3338eb5690446))
* **deps:** update dependency openfeature to 2.14.1 ([#265](https://github.com/open-feature/cli/issues/265)) ([1219982](https://github.com/open-feature/cli/commit/1219982971faf0fdbd53a0c65f1e01988c4f74a8))
* **deps:** update docker/login-action action to v3.7.0 ([#266](https://github.com/open-feature/cli/issues/266)) ([b92f382](https://github.com/open-feature/cli/commit/b92f38293752fd8f1a7953b03c3b505481c28976))
* **deps:** update docker/setup-buildx-action action to v3.12.0 ([#267](https://github.com/open-feature/cli/issues/267)) ([7a21555](https://github.com/open-feature/cli/commit/7a2155534b911b7bc18d882b313c6fd8ee22f6f9))
* **deps:** update docker/setup-qemu-action action to v3.7.0 ([#268](https://github.com/open-feature/cli/issues/268)) ([295dac5](https://github.com/open-feature/cli/commit/295dac5bfd43b53890066caf2ad563310561593f))
* **deps:** update golangci/golangci-lint-action action to v9.3.0 ([#269](https://github.com/open-feature/cli/issues/269)) ([e9b8122](https://github.com/open-feature/cli/commit/e9b8122c73c9bcef177717d68c8f663f2652ce26))
* **deps:** update marocchino/sticky-pull-request-comment action to v2.9.4 ([#272](https://github.com/open-feature/cli/issues/272)) ([6fe32f2](https://github.com/open-feature/cli/commit/6fe32f2c23ae2c8c653e9b09902f707d41ed2935))
* **deps:** update module dagger.io/dagger to v0.21.10 ([#282](https://github.com/open-feature/cli/issues/282)) ([bbed299](https://github.com/open-feature/cli/commit/bbed299f4e42047ad025fe9e0eb9e6167b23f5e3))
* **deps:** update module dagger.io/dagger to v0.21.9 ([#273](https://github.com/open-feature/cli/issues/273)) ([9aaca4d](https://github.com/open-feature/cli/commit/9aaca4dc747b78846b6f90f00df87134c181da1c))
* **deps:** update module github.com/invopop/jsonschema to v0.14.0 ([#274](https://github.com/open-feature/cli/issues/274)) ([cc53654](https://github.com/open-feature/cli/commit/cc53654905bb3f075477a8d3e5f2c773443af806))
* **deps:** update module github.com/oapi-codegen/runtime to v1.7.0 ([#275](https://github.com/open-feature/cli/issues/275)) ([0dcc4aa](https://github.com/open-feature/cli/commit/0dcc4aa18a24cef1c3a5bfb2df8f10d84087077d))
* **deps:** update module github.com/pterm/pterm to v0.12.83 ([#259](https://github.com/open-feature/cli/issues/259)) ([3de34c9](https://github.com/open-feature/cli/commit/3de34c9969c702565d9603c2f6f306b19a3bbdbf))
* **deps:** update module github.com/pterm/pterm to v0.12.84 ([#286](https://github.com/open-feature/cli/issues/286)) ([096569e](https://github.com/open-feature/cli/commit/096569e66cfdc0609ba7e345ab5eedc89da15044))
* **deps:** update module github.com/stretchr/testify to v1.12.1 ([#276](https://github.com/open-feature/cli/issues/276)) ([901797c](https://github.com/open-feature/cli/commit/901797cac331d1acdb26ff3e6f2a33f9ca163210))
* **deps:** update module go.yaml.in/yaml/v3 to v3.0.5 ([#260](https://github.com/open-feature/cli/issues/260)) ([2d01e2e](https://github.com/open-feature/cli/commit/2d01e2e9fdc65aa474080bf76ffd003a100b144e))
* **deps:** update module golang.org/x/term to v0.46.0 ([#277](https://github.com/open-feature/cli/issues/277)) ([be1cb3b](https://github.com/open-feature/cli/commit/be1cb3b8de48a63495165dfe2c7b93efde54b6e6))
* **deps:** update module golang.org/x/term to v0.47.0 ([#284](https://github.com/open-feature/cli/issues/284)) ([8e1d3fe](https://github.com/open-feature/cli/commit/8e1d3febd804a8892da91dd71bfa352aa71d0615))
* **deps:** update module golang.org/x/text to v0.42.0 ([#278](https://github.com/open-feature/cli/issues/278)) ([3c31485](https://github.com/open-feature/cli/commit/3c31485d20c865933e8705a282c5cc19b13f0e8c))
* **deps:** update module golang.org/x/text to v0.43.0 ([#285](https://github.com/open-feature/cli/issues/285)) ([c66a4a5](https://github.com/open-feature/cli/commit/c66a4a514004408510b2571655ba5cab3096f24d))
* **deps:** update module golang.org/x/tools to v0.50.0 ([#279](https://github.com/open-feature/cli/issues/279)) ([e6f58b2](https://github.com/open-feature/cli/commit/e6f58b2fa8eda1af8564fb129b9a3c4bb86448ea))
* **deps:** update module golang.org/x/tools to v0.52.0 ([#283](https://github.com/open-feature/cli/issues/283)) ([172b98b](https://github.com/open-feature/cli/commit/172b98b20211d588beb5f07603a7cab5ecb9c96a))
* resolve open dependabot security alerts ([#249](https://github.com/open-feature/cli/issues/249)) ([ed72dad](https://github.com/open-feature/cli/commit/ed72dadaad978bce8f5fcf415e42753c94e137ff))
* resolve open dependabot security alerts ([#252](https://github.com/open-feature/cli/issues/252)) ([784196c](https://github.com/open-feature/cli/commit/784196cc0b864f18bb0e593a64f84152266e763b))
* resolve open dependabot security alerts ([#253](https://github.com/open-feature/cli/issues/253)) ([a64d25c](https://github.com/open-feature/cli/commit/a64d25c5a8e4b9cb7e5b457f965365ec9a2a149c))
* resolve open dependabot security alerts ([#254](https://github.com/open-feature/cli/issues/254)) ([a821f16](https://github.com/open-feature/cli/commit/a821f163d7a983b746d18e2b9f83a5ed91c39ab0))
* resolve open dependabot security alerts ([#255](https://github.com/open-feature/cli/issues/255)) ([7f79478](https://github.com/open-feature/cli/commit/7f7947846d795edce8be0647dc861d3880fed5b2))


### 📚 Documentation

* add mise as installation method ([#288](https://github.com/open-feature/cli/issues/288)) ([ede9b56](https://github.com/open-feature/cli/commit/ede9b5674e009c39aca5bca4cd30b67675201947))

## [0.4.1](https://github.com/open-feature/cli/compare/v0.4.0...v0.4.1) (2026-04-28)


### 🐛 Bug Fixes

* **security:** update vulnerability-updates [security] ([#233](https://github.com/open-feature/cli/issues/233)) ([91ac14a](https://github.com/open-feature/cli/commit/91ac14ad40e0cbffbff87c1ac7cc3486fedf7c8c))
* **security:** update vulnerability-updates to v1.43.0 [security] ([#237](https://github.com/open-feature/cli/issues/237)) ([b96b303](https://github.com/open-feature/cli/commit/b96b303b7cbce1df8e8d738ca9463a39f23033fd))


### 🧹 Chore

* align remaining Go 1.25 references in docs and test go.mod ([#242](https://github.com/open-feature/cli/issues/242)) ([e7e367d](https://github.com/open-feature/cli/commit/e7e367d3f802edd3f79f9320ea85091f3ea2111a))
* **deps:** replace archived gopkg.in/yaml.v3 with go.yaml.in/yaml/v3 ([#240](https://github.com/open-feature/cli/issues/240)) ([1cf2beb](https://github.com/open-feature/cli/commit/1cf2bebb1058536fe1c0e8630383f05c498b6833))
* resolve open dependabot security alerts ([#244](https://github.com/open-feature/cli/issues/244)) ([1046097](https://github.com/open-feature/cli/commit/1046097037747074337406c3fb30eb165909a6c1))

## [0.4.0](https://github.com/open-feature/cli/compare/v0.3.16...v0.4.0) (2026-03-09)


### ⚠ BREAKING CHANGES

* **angular:** use [flagNameFeatureFlag] selector for generated directives ([#227](https://github.com/open-feature/cli/issues/227))

### 🐛 Bug Fixes

* **security:** update module go.opentelemetry.io/otel/sdk to v1.40.0 [security] ([#231](https://github.com/open-feature/cli/issues/231)) ([84e1677](https://github.com/open-feature/cli/commit/84e16772882eb08235766640417db00674cd3367))


### ✨ New Features

* **angular:** add convenience value method alongside details method in generated service ([#228](https://github.com/open-feature/cli/issues/228)) ([96cc00e](https://github.com/open-feature/cli/commit/96cc00e4123834108893133cada8f905e4f716e5))


### 🧹 Chore

* update oapi codegen lib to fix generated output ([#232](https://github.com/open-feature/cli/issues/232)) ([4eb87c9](https://github.com/open-feature/cli/commit/4eb87c98e065019ff60eca0ea0a730311e9e5a8a))


### 🔄 Refactoring

* **angular:** use [flagNameFeatureFlag] selector for generated directives ([36028e0](https://github.com/open-feature/cli/commit/36028e029f4fa12c65ed26237a266c93ef9ce5ce))
* **angular:** use [flagNameFeatureFlag] selector for generated directives ([#227](https://github.com/open-feature/cli/issues/227)) ([36028e0](https://github.com/open-feature/cli/commit/36028e029f4fa12c65ed26237a266c93ef9ce5ce))

## [0.3.16](https://github.com/open-feature/cli/compare/v0.3.15...v0.3.16) (2026-02-19)


### 🔄 Refactoring

* **generator/angular:** extend FeatureFlagDirective&lt;T&gt; instead of using hostDirectives ([#218](https://github.com/open-feature/cli/issues/218)) ([ea36a20](https://github.com/open-feature/cli/commit/ea36a2058c05b04b73e9c328913023b4ac386e73))

## [0.3.15](https://github.com/open-feature/cli/compare/v0.3.14...v0.3.15) (2026-02-09)


### 🐛 Bug Fixes

* **generator:** dotnet dependency injection issue ([#209](https://github.com/open-feature/cli/issues/209)) ([2cc23ee](https://github.com/open-feature/cli/commit/2cc23ee64c1bb009b0d858b0e79b52ed428bf22c))


### 🧹 Chore

* downgrade version from 0.3.15 to 0.3.14 ([#214](https://github.com/open-feature/cli/issues/214)) ([32a1a40](https://github.com/open-feature/cli/commit/32a1a40d71a5cf0e1f6bc60697e10464438f45a8))
* **main:** release 0.3.15 ([#211](https://github.com/open-feature/cli/issues/211)) ([9c5b634](https://github.com/open-feature/cli/commit/9c5b6345a4380438114a4e2b5c1e12839c55a43f))

## [0.3.14](https://github.com/open-feature/cli/compare/v0.3.13...v0.3.14) (2026-02-03)


### 🐛 Bug Fixes

* **204:** add `#nullable enabled` directive on top of generated file ([#205](https://github.com/open-feature/cli/issues/205)) ([0ce3710](https://github.com/open-feature/cli/commit/0ce371058a1502b54cb8d2e6ecf95ebb999a43bc))


### ✨ New Features

* **202:** support angular generator ([#203](https://github.com/open-feature/cli/issues/203)) ([c06c4ba](https://github.com/open-feature/cli/commit/c06c4ba4c3c8f712ea5632d3f7f63c3b66d436c9))
* add manifest delete command  ([#206](https://github.com/open-feature/cli/issues/206)) ([f0c10b9](https://github.com/open-feature/cli/commit/f0c10b9a8257773bf18865364497772480ddacdc))
* enforce unique flag keys in manifest validation ([#200](https://github.com/open-feature/cli/issues/200)) ([dd79d9e](https://github.com/open-feature/cli/commit/dd79d9ef09338a9051b1529f5fca95ade34e3a26)), closes [#193](https://github.com/open-feature/cli/issues/193)


### 🧹 Chore

* wire CLI version via ldflags at build time ([#199](https://github.com/open-feature/cli/issues/199)) ([e8dd221](https://github.com/open-feature/cli/commit/e8dd22184b510102ab6f46753ab3a32b61272a5b))

## [0.3.13](https://github.com/open-feature/cli/compare/v0.3.12...v0.3.13) (2026-01-15)


### ✨ New Features

* **cli:** support custom templates via `--template` flag ([#198](https://github.com/open-feature/cli/issues/198)) ([3549cf7](https://github.com/open-feature/cli/commit/3549cf7ea217e7f32d3719d7d9d67c81f8ab1580))


### 🧹 Chore

* add linter config file and fix findings ([#196](https://github.com/open-feature/cli/issues/196)) ([3311004](https://github.com/open-feature/cli/commit/33110049b72495e35cf121fa7b3ec577fcd04b73))
* update copyright to OpenFeature Maintainers ([#187](https://github.com/open-feature/cli/issues/187)) ([b255228](https://github.com/open-feature/cli/commit/b2552286a1d2bdb22640c1e26d7fc7dc2a5640d7))
* update go generator with go-sdk v1.17.0 ([#189](https://github.com/open-feature/cli/issues/189)) ([6cb2453](https://github.com/open-feature/cli/commit/6cb2453b8d9b3eac485dc6031e575b0a730bfa82))


### 📚 Documentation

* comprehensive documentation updates for OpenAPI patterns and contributor guide ([#179](https://github.com/open-feature/cli/issues/179)) ([ea5023b](https://github.com/open-feature/cli/commit/ea5023bc6f1fcc98cb085095ec02769bf92bc557))

## [0.3.12](https://github.com/open-feature/cli/compare/v0.3.11...v0.3.12) (2025-11-07)


### 🐛 Bug Fixes

* correct compare order ([#184](https://github.com/open-feature/cli/issues/184)) ([8b8f23d](https://github.com/open-feature/cli/commit/8b8f23df14b2464c0fff3c34480a28a4bb7b1834))


### 🔄 Refactoring

* rename flag-source-url to provider-url for consistency ([#181](https://github.com/open-feature/cli/issues/181)) ([79b362e](https://github.com/open-feature/cli/commit/79b362e70f42a29574b1e92f0ccac5d1d6082337))

## [0.3.11](https://github.com/open-feature/cli/compare/v0.3.10...v0.3.11) (2025-11-07)


### ✨ New Features

* improve compare command ([#182](https://github.com/open-feature/cli/issues/182)) ([a3c8d07](https://github.com/open-feature/cli/commit/a3c8d07f2346e7a7b0c218f253ebf9ad47613ee4))

## [0.3.10](https://github.com/open-feature/cli/compare/v0.3.9...v0.3.10) (2025-11-06)


### ✨ New Features

* push command ([#170](https://github.com/open-feature/cli/issues/170)) ([95785d8](https://github.com/open-feature/cli/commit/95785d8ec862179fccca36df325bb218b567b9ec))

## [0.3.9](https://github.com/open-feature/cli/compare/v0.3.8...v0.3.9) (2025-10-28)


### 🐛 Bug Fixes

* add buildx to release pipeline ([002c982](https://github.com/open-feature/cli/commit/002c98254cec39ba226fe42a8d8582790867554d))

## [0.3.8](https://github.com/open-feature/cli/compare/v0.3.7...v0.3.8) (2025-10-28)


### 🐛 Bug Fixes

* fix invalid gorelease configuration preventing new releases ([#175](https://github.com/open-feature/cli/issues/175)) ([e20442d](https://github.com/open-feature/cli/commit/e20442de78510d92980fb46d4fd28779e80c3b70))

## [0.3.7](https://github.com/open-feature/cli/compare/v0.3.6...v0.3.7) (2025-10-28)


### ✨ New Features

* add interactive prompting to manifest add command ([#174](https://github.com/open-feature/cli/issues/174)) ([9d8b2ce](https://github.com/open-feature/cli/commit/9d8b2cea4f930b0091e064fd176366a63d65e3aa))
* adds ability to access original flag keys post-generation ([#167](https://github.com/open-feature/cli/issues/167)) ([fe326f6](https://github.com/open-feature/cli/commit/fe326f6b8838f897ba3309fe09e6284758d2d8b9))
* manifest command group for adding and listing flags in manifest ([#168](https://github.com/open-feature/cli/issues/168)) ([3d3f7a6](https://github.com/open-feature/cli/commit/3d3f7a667d4dc05a0ac9d8cf9108e19cda240465))


### 📚 Documentation

* fix typo in the readme ([96d37f1](https://github.com/open-feature/cli/commit/96d37f1219deb36c4265566be6c108344da9d9eb))
* update README.md formatting for openfeature.dev website docs ([#172](https://github.com/open-feature/cli/issues/172)) ([cd4b29f](https://github.com/open-feature/cli/commit/cd4b29f82870c8cd3e81288affbd1a6f347f9849))

## [0.3.6](https://github.com/open-feature/cli/compare/v0.3.5...v0.3.6) (2025-08-29)


### 🐛 Bug Fixes

* **deps:** update module dagger.io/dagger to v0.18.10 ([#136](https://github.com/open-feature/cli/issues/136)) ([8b70612](https://github.com/open-feature/cli/commit/8b706124721dfd2a904d102235baeb445e67cce0))
* **deps:** update module dagger.io/dagger to v0.18.11 ([#142](https://github.com/open-feature/cli/issues/142)) ([2835e3c](https://github.com/open-feature/cli/commit/2835e3cf1066e8446c472bd65b01cec20c864457))
* **deps:** update module dagger.io/dagger to v0.18.12 ([#143](https://github.com/open-feature/cli/issues/143)) ([cf962d9](https://github.com/open-feature/cli/commit/cf962d967c8ada93cb0b4959d4b0bd7ae9508e08))
* **deps:** update module github.com/pterm/pterm to v0.12.81 ([#129](https://github.com/open-feature/cli/issues/129)) ([a25f90a](https://github.com/open-feature/cli/commit/a25f90a65b50d4218b905351f9ed0504d1e54fba))
* **security:** update module github.com/go-viper/mapstructure/v2 to v2.3.0 [security] ([#149](https://github.com/open-feature/cli/issues/149)) ([616b446](https://github.com/open-feature/cli/commit/616b446ca18a816c5fea89811555c30188734c11))
* **security:** update module github.com/go-viper/mapstructure/v2 to v2.4.0 [security] ([#151](https://github.com/open-feature/cli/issues/151)) ([9d635ac](https://github.com/open-feature/cli/commit/9d635ac4520b0100970b7f6f64f2d1b5b0532bc4))


### ✨ New Features

* `openfeature pull` command ([#147](https://github.com/open-feature/cli/issues/147)) ([c517e87](https://github.com/open-feature/cli/commit/c517e8722e749e296687cc9917b8e02cc7a60f8a))
* basic object flags ([#141](https://github.com/open-feature/cli/issues/141)) ([288023c](https://github.com/open-feature/cli/commit/288023c5ddd03095e6d545bf4062374758b33c82))
* **flagset:** improve validation error formatting in Load function ([#119](https://github.com/open-feature/cli/issues/119)) ([8eec779](https://github.com/open-feature/cli/commit/8eec77965ab1b14121f7492a1b08bdaadd765bd9))
* **flagset:** improve validation error formatting in Load function [#110](https://github.com/open-feature/cli/issues/110) ([8eec779](https://github.com/open-feature/cli/commit/8eec77965ab1b14121f7492a1b08bdaadd765bd9))
* integration tests for nodejs generator ([#140](https://github.com/open-feature/cli/issues/140)) ([b867485](https://github.com/open-feature/cli/commit/b8674851013d9bd6d374c78ff781e0b210aa6686))


### 🧹 Chore

* add merge group trigger to pr lint ([32f912a](https://github.com/open-feature/cli/commit/32f912a08973a1e3a5127739691ddd314f094b96))
* add renovate.json file [#122](https://github.com/open-feature/cli/issues/122) ([#124](https://github.com/open-feature/cli/issues/124)) ([83dac70](https://github.com/open-feature/cli/commit/83dac705b9bfe00725e23c07cd7154d4e0877f22))
* **deps:** update alpine docker tag to v3.22 ([#130](https://github.com/open-feature/cli/issues/130)) ([11b9c34](https://github.com/open-feature/cli/commit/11b9c34d86ab72e25387f9efb8f5453dc19f9dd1))
* **deps:** update dagger/dagger-for-github action to v7 ([#132](https://github.com/open-feature/cli/issues/132)) ([1b4d062](https://github.com/open-feature/cli/commit/1b4d0620450b94a628445a9f753b543b1159d8a6))
* **deps:** update dependency microsoft.extensions.dependencyinjection to 8.0.1 ([#127](https://github.com/open-feature/cli/issues/127)) ([3ec8443](https://github.com/open-feature/cli/commit/3ec8443823455b546245f999904923a197833e4f))
* **deps:** update dependency microsoft.extensions.dependencyinjection to 9.0.6 ([#138](https://github.com/open-feature/cli/issues/138)) ([5d7a607](https://github.com/open-feature/cli/commit/5d7a60754a612054d65ef9094fa01f40156b39b2))
* **deps:** update dependency microsoft.extensions.dependencyinjection to v9 ([#133](https://github.com/open-feature/cli/issues/133)) ([51232fe](https://github.com/open-feature/cli/commit/51232fea1cd7a9ad22cd6533d227f55778de37eb))
* **deps:** update dependency openfeature to 2.6.0 ([#131](https://github.com/open-feature/cli/issues/131)) ([35533dc](https://github.com/open-feature/cli/commit/35533dceb01f52e59f258ef5583455a938bf658f))
* **deps:** update dependency openfeature to 2.7.0 ([#144](https://github.com/open-feature/cli/issues/144)) ([2003666](https://github.com/open-feature/cli/commit/2003666eaa0637ab57337d2d657701558dc1e5f6))
* **deps:** update golangci/golangci-lint-action action to v8 ([#134](https://github.com/open-feature/cli/issues/134)) ([4f909c1](https://github.com/open-feature/cli/commit/4f909c10686183057d01c304e1495a2987c1edf5))
* fix the directory structure ([#121](https://github.com/open-feature/cli/issues/121)) ([bcd11ea](https://github.com/open-feature/cli/commit/bcd11ea9c8115c1c7fd925f13613a332359de700))
* revert golang ci lint to v6 ([594cf53](https://github.com/open-feature/cli/commit/594cf538be3eab815ab40473c20dbf551adf87f5))
* upgrade dependencies ([#123](https://github.com/open-feature/cli/issues/123)) ([79d3dce](https://github.com/open-feature/cli/commit/79d3dceb3ad306b6c04c9e3c64285b5ffec3b05a))

## [0.3.5](https://github.com/open-feature/cli/compare/v0.3.4...v0.3.5) (2025-05-20)


### 🐛 Bug Fixes

* Naming of generated java class ([#111](https://github.com/open-feature/cli/issues/111)) ([49e65c8](https://github.com/open-feature/cli/commit/49e65c828330abb732eb3b9cf85850bb5ac36531))

## [0.3.4](https://github.com/open-feature/cli/compare/v0.3.3...v0.3.4) (2025-05-14)


### ✨ New Features

* add java generator ([#107](https://github.com/open-feature/cli/issues/107)) ([9a9f11f](https://github.com/open-feature/cli/commit/9a9f11fc6c6a8ffa38870e62ac26d9f8f679825b))
* adds compare command ([#93](https://github.com/open-feature/cli/issues/93)) ([063cfca](https://github.com/open-feature/cli/commit/063cfca2d79c9f75e181422ec375e300e020e57f))
* introduce dagger for integration testing and ci ([#100](https://github.com/open-feature/cli/issues/100)) ([96f4cde](https://github.com/open-feature/cli/commit/96f4cde0f87b8daf70e02c1d4ca3bcec018fee02))

## [0.3.3](https://github.com/open-feature/cli/compare/v0.3.2...v0.3.3) (2025-04-18)


### 🐛 Bug Fixes

* use the correct json schema url in init command ([#96](https://github.com/open-feature/cli/issues/96)) ([412a117](https://github.com/open-feature/cli/commit/412a1174b5dfe9ba77e18ec57d5a761711067386))


### ✨ New Features

* add codegen for NestJS ([#99](https://github.com/open-feature/cli/issues/99)) ([5210429](https://github.com/open-feature/cli/commit/5210429e39c10c91482cb0a0a8b2f4431a0aa182))
* **csharp:** added generator and integration tests ([#97](https://github.com/open-feature/cli/issues/97)) ([ae64581](https://github.com/open-feature/cli/commit/ae645813c48b5ef10d8557406e7ab5c96ce3df69))
* Python generator ([#95](https://github.com/open-feature/cli/issues/95)) ([1f8f43a](https://github.com/open-feature/cli/commit/1f8f43ae049fcf7c4feba3edaa697329688f7343))


### 🧹 Chore

* automate project standards before push ([#94](https://github.com/open-feature/cli/issues/94)) ([e32547f](https://github.com/open-feature/cli/commit/e32547f73495a525ed4ef5e2cadd45642d6fb172))

## [0.3.2](https://github.com/open-feature/cli/compare/v0.3.1...v0.3.2) (2025-04-02)


### ✨ New Features

* add contributing guide and generator readme ([#80](https://github.com/open-feature/cli/issues/80)) ([05e094d](https://github.com/open-feature/cli/commit/05e094db68c210271205f6a043fc885d1a3c23b8)), closes [#69](https://github.com/open-feature/cli/issues/69)
* add nodejs generator ([#91](https://github.com/open-feature/cli/issues/91)) ([a40b6a4](https://github.com/open-feature/cli/commit/a40b6a4d31d6f290ccdd9475bedbbe947aad510e))
* add script to install the latest binary ([#85](https://github.com/open-feature/cli/issues/85)) ([afa46d0](https://github.com/open-feature/cli/commit/afa46d00b303de8bf34197369fe34fd6022c34b9))
* **cli:** add stability annotations to generated Markdown documentation ([#88](https://github.com/open-feature/cli/issues/88)) ([9102d13](https://github.com/open-feature/cli/commit/9102d1390ace7e3b285ae4ce38208b229de59cbf))
* consolidate logging and support debug flag ([#92](https://github.com/open-feature/cli/issues/92)) ([3fbd947](https://github.com/open-feature/cli/commit/3fbd94726d581f1911ad8e539b004dd843503ef4))


### 📚 Documentation

* add install, quick start, commands, and more to readme ([#90](https://github.com/open-feature/cli/issues/90)) ([9244276](https://github.com/open-feature/cli/commit/9244276fc47128a7a304ef22732ad5dcde38c3e8))

## [0.3.1](https://github.com/open-feature/cli/compare/v0.3.0...v0.3.1) (2025-03-18)


### 🐛 Bug Fixes

* binary name referenced in the dockerfile ([0e28e8e](https://github.com/open-feature/cli/commit/0e28e8ec3b4108eee6ae43f587201ff7cbf18020))

## [0.3.0](https://github.com/open-feature/cli/compare/v0.2.0...v0.3.0) (2025-03-18)


### ⚠ BREAKING CHANGES

* change binary name ([#82](https://github.com/open-feature/cli/issues/82))

### 🧹 Chore

* change binary name ([#82](https://github.com/open-feature/cli/issues/82)) ([fdfe561](https://github.com/open-feature/cli/commit/fdfe561d49e17017af5165dfe0eec359387935e4))

## [0.2.0](https://github.com/open-feature/cli/compare/v0.1.10...v0.2.0) (2025-03-18)


### ⚠ BREAKING CHANGES

* add init command, update cli flags, support a config file ([#71](https://github.com/open-feature/cli/issues/71))

### 🧹 Chore

* rename the checksum file ([34afca6](https://github.com/open-feature/cli/commit/34afca62ab6cf229f38b0cc81d6f6443cf1ac8ea))
* upgrade viper to 1.20 ([#78](https://github.com/open-feature/cli/issues/78)) ([6c36ee9](https://github.com/open-feature/cli/commit/6c36ee90f796cdabe318ef59aec9de3d93c3ffd5))


### 🔄 Refactoring

* add init command, update cli flags, support a config file ([#71](https://github.com/open-feature/cli/issues/71)) ([106bf9d](https://github.com/open-feature/cli/commit/106bf9ddfe93673d956487bcf84667d550543aa0))

## [0.1.10](https://github.com/open-feature/cli/compare/v0.1.9...v0.1.10) (2025-01-27)


### ✨ New Features

* add doc gen, move schema path, add tests, fix react gen ([#68](https://github.com/open-feature/cli/issues/68)) ([68a72ee](https://github.com/open-feature/cli/commit/68a72ee929b134fb787396019102ade3fae3f697))
* update golang output ([#63](https://github.com/open-feature/cli/issues/63)) ([0e7db02](https://github.com/open-feature/cli/commit/0e7db0209e13b672329fc2f4578cdb700db7b826))


### 🧹 Chore

* go mod tidy, gitignore dist folder ([1530d38](https://github.com/open-feature/cli/commit/1530d38dd3b127d80457512e8a0da87f4f38f293))
* switch base image from distroless to alpine ([#67](https://github.com/open-feature/cli/issues/67)) ([60955af](https://github.com/open-feature/cli/commit/60955af1a9fe89b62f8508ecd97284b899b50786))

## [0.1.9](https://github.com/open-feature/cli/compare/v0.1.8...v0.1.9) (2024-11-27)


### 🧹 Chore

* remove empty testutils package ([#55](https://github.com/open-feature/cli/issues/55)) ([9dc1d9f](https://github.com/open-feature/cli/commit/9dc1d9fbc3751b53956e4c61cd43df63edca9f19))
* update back to previous mkdir permissions ([#61](https://github.com/open-feature/cli/issues/61)) ([515b534](https://github.com/open-feature/cli/commit/515b5340b5d61879bf2fdb786ea38cbbe0a24247))

## [0.1.8](https://github.com/open-feature/cli/compare/v0.1.7...v0.1.8) (2024-10-31)


### 🐛 Bug Fixes

* docker publishing ([c663816](https://github.com/open-feature/cli/commit/c663816e33d0a020c1bd4db110ac0e4f451ff7b1))

## [0.1.7](https://github.com/open-feature/cli/compare/v0.1.6...v0.1.7) (2024-10-31)


### 🐛 Bug Fixes

* docker publishing ([2d24d51](https://github.com/open-feature/cli/commit/2d24d5141c0822edb7254f38efdabaa6e9b5b351))

## [0.1.6](https://github.com/open-feature/cli/compare/v0.1.5...v0.1.6) (2024-10-31)


### 📚 Documentation

* switch from code gen to cli ([#47](https://github.com/open-feature/cli/issues/47)) ([7a1f9f3](https://github.com/open-feature/cli/commit/7a1f9f304cc9c512b407b19986fbd82e3b80fe53))


### 🔄 Refactoring

* change name of go module ([#46](https://github.com/open-feature/cli/issues/46)) ([e3058db](https://github.com/open-feature/cli/commit/e3058db6d7f4feef4780df6a5f1772e05b82571a))

## [0.1.5](https://github.com/open-feature/codegen/compare/v0.1.4...v0.1.5) (2024-10-22)


### 🐛 Bug Fixes

* container copy command ([#40](https://github.com/open-feature/codegen/issues/40)) ([8448543](https://github.com/open-feature/codegen/commit/8448543fda56a3d68851cf44a4735c1902bf5b98))

## [0.1.4](https://github.com/open-feature/codegen/compare/v0.1.3...v0.1.4) (2024-10-22)


### ✨ New Features

* add version command ([#38](https://github.com/open-feature/codegen/issues/38)) ([c13a448](https://github.com/open-feature/codegen/commit/c13a4486b9b42f3e4a6f34abd43a87aecf91355e))

## [0.1.3](https://github.com/open-feature/codegen/compare/v0.1.2...v0.1.3) (2024-10-22)


### 🐛 Bug Fixes

* set github token for release process ([a2fe4aa](https://github.com/open-feature/codegen/commit/a2fe4aa33e380e86925480e7233eeed4bfb9ed90))

## [0.1.2](https://github.com/open-feature/codegen/compare/v0.1.1...v0.1.2) (2024-10-22)


### ✨ New Features

* add basic react support ([#31](https://github.com/open-feature/codegen/issues/31)) ([757ab66](https://github.com/open-feature/codegen/commit/757ab66b7fde7103ca6f5cb7f10c0632073b58d8))


### 🔄 Refactoring

* change folder, package structure; integrate with cobra ([#27](https://github.com/open-feature/codegen/issues/27)) ([850c694](https://github.com/open-feature/codegen/commit/850c694c84fad1a71722a1b1e620f1473bc2d2ab))

## [0.1.1](https://github.com/open-feature/codegen/compare/v0.1.0...v0.1.1) (2024-10-04)


### 🐛 Bug Fixes

* release permissions ([#25](https://github.com/open-feature/codegen/issues/25)) ([dc07cdf](https://github.com/open-feature/codegen/commit/dc07cdfe5487c0a22209c54d0ee195bbdcf1b5ed))

## [0.1.0](https://github.com/open-feature/codegen/compare/v0.0.1...v0.1.0) (2024-10-04)


### ⚠ BREAKING CHANGES

* lower json schema version, rename number to float ([#12](https://github.com/open-feature/codegen/issues/12))

### ✨ New Features

* Fixing problems with generated code for golang and adding sample manifest for testing. ([#22](https://github.com/open-feature/codegen/issues/22)) ([558e964](https://github.com/open-feature/codegen/commit/558e9640b8756e9cacccfdb23f136d95bd81629b))
* initial CLI for codegen with support for golang strongly typed accessors ([#13](https://github.com/open-feature/codegen/issues/13)) ([e8f3d3e](https://github.com/open-feature/codegen/commit/e8f3d3ea2815b7d5473746e71f1bedc856e723c8))
* lower json schema version, rename number to float ([#12](https://github.com/open-feature/codegen/issues/12)) ([ed844b4](https://github.com/open-feature/codegen/commit/ed844b43a3d05113b49b39a1e368d0ee3c308dc9))


### 📚 Documentation

* Add initial flag manifest schema ([#9](https://github.com/open-feature/codegen/issues/9)) ([fac35ca](https://github.com/open-feature/codegen/commit/fac35caff88e1ef9a9c5ff1e8624040d91db9307))


### 🔄 Refactoring

* change the case of the flag manifest to camel case. ([#19](https://github.com/open-feature/codegen/issues/19)) ([fbac8ce](https://github.com/open-feature/codegen/commit/fbac8ce70dda766aff437b59286beb0579aa8472))
* embed flag manifest schema into code and moves files around ([#18](https://github.com/open-feature/codegen/issues/18)) ([aa9d3b0](https://github.com/open-feature/codegen/commit/aa9d3b03f0ece5295f6ce7be1f9093ed8ee9200f))
