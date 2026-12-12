# Changelog

## [1.9.0](https://github.com/hbollon/go-edlib/compare/v1.8.0...v1.9.0) (2026-12-12)


### Features

* **lcs:** add LCSSimilarity ([a5b5c53](https://github.com/hbollon/go-edlib/commit/a5b5c53e135b1e66648899f3d8ba96da72a1fd66))


### Bug Fixes

* count repeated words once in Jaccard and cosine similarity ([#32](https://github.com/hbollon/go-edlib/issues/32)) ([5342031](https://github.com/hbollon/go-edlib/commit/53420316f3702fe38d4f21931ee397a09878ab77))
* handle a zero or negative quantity in FuzzySearchSet and FuzzySearchSetThreshold ([f41df80](https://github.com/hbollon/go-edlib/commit/f41df80e87acf28e1f91dc86267cad9fcce9a73d))
* **lcs:** normalize LCS similarity by the sum of string lengths ([a5b5c53](https://github.com/hbollon/go-edlib/commit/a5b5c53e135b1e66648899f3d8ba96da72a1fd66))
* **qgram:** return a defined similarity instead of NaN when there are no shingles ([0cad791](https://github.com/hbollon/go-edlib/commit/0cad791082221fc1b032a71a303cf5dc3deef21f))
* **shingle:** return no shingles for a negative length instead of panicking ([368bd74](https://github.com/hbollon/go-edlib/commit/368bd74c95dc66252d07fe2db783f1c4b166c9ed))
* **similarity:** return 1 for two empty strings in every similarity ([e46035e](https://github.com/hbollon/go-edlib/commit/e46035edd3aa69d9e9b36afc4cf2e694a01286d4))
* **similarity:** return 1 instead of NaN for two empty strings ([9e5cbc3](https://github.com/hbollon/go-edlib/commit/9e5cbc35d264b1c1f8160bd46126641d83743d29))
* **similarity:** return a defined similarity instead of NaN for strings shorter than splitLength ([26a785c](https://github.com/hbollon/go-edlib/commit/26a785c4eb97a7835cc2be41f0722e301301059b)), closes [#35](https://github.com/hbollon/go-edlib/issues/35)

## [1.8.0](https://github.com/hbollon/go-edlib/compare/v1.7.0...v1.8.0) (2026-11-22)


### Features

* require Go 1.24 and pin toolchain to 1.27.4 ([3609e0d](https://github.com/hbollon/go-edlib/commit/3609e0d3f2925846b5204908115c739de5b7a25a))


### Bug Fixes

* **jaro:** round transpositions down and apply Winkler boost only above 0.7 ([#29](https://github.com/hbollon/go-edlib/issues/29)) ([d4b6078](https://github.com/hbollon/go-edlib/commit/d4b607803c1dd6a89b0a577617eb88b20876b14e)), closes [#28](https://github.com/hbollon/go-edlib/issues/28)
* **lcs:** count LCSEditDistance in runes for empty-string inputs ([#27](https://github.com/hbollon/go-edlib/issues/27)) ([51e5abe](https://github.com/hbollon/go-edlib/commit/51e5abe82344f263f3d98793317b94ee178bbca9))

## [1.7.0](https://github.com/hbollon/go-edlib/compare/v1.6.0...v1.7.0) (2025-08-19)


### Features

* reduce OSADamerau–Levenshtein space complexity from O(m*n) to O(3 * min(m,n)) ([#17](https://github.com/hbollon/go-edlib/issues/17)) ([37da2e1](https://github.com/hbollon/go-edlib/commit/37da2e108e4e0edc01b3b63f74240925aa359aa6))


### Bug Fixes

* **v1/algo:** invalid q-gram similarity calculation ([#22](https://github.com/hbollon/go-edlib/issues/22)) ([12ac3d7](https://github.com/hbollon/go-edlib/commit/12ac3d78fb78e00261e0ac4aa2951368e5f82941))

## [1.5.0](https://www.github.com/hbollon/go-edlib/compare/v1.4.0...v1.5.0) (2021-11-21)


### Features

* add k-gram shingle to Jaccard/Cosine sim ([#11](https://www.github.com/hbollon/go-edlib/issues/11)) ([24d61a6](https://www.github.com/hbollon/go-edlib/commit/24d61a62ee09eef2a930322cfbb0d4f13f13c5ca))
