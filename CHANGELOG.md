# Changelog

All notable changes to this project are documented here.

Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [0.18.0](https://github.com/ingeniomaps/raioz/compare/v0.17.0...v0.18.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* **up:** `up --profile X` starts only the services of that profile, the untagged ones and what they need. It fails when no service declares X, or when the config is `kind: meta`.
* **cli:** the error of a failed command is on stderr. Scripts that read it from stdout must redirect it with `2>&1`.
* **config:** .raioz.json is read only by `raioz migrate yaml`. `raioz down` fails when Docker is unreachable unless --force-state-cleanup is given.
* **config:** a declared `version:` other than "1" fails the load in every command, `down` included. Set `version: "1"`, or update raioz if the file was written for a newer release.

### Features

* **config:** drop the .raioz.json format ([0ebfb70](https://github.com/ingeniomaps/raioz/commit/0ebfb701ab28397703bd0c2da93180514437a8f9))
* **config:** refuse unsupported schema versions ([3661dd7](https://github.com/ingeniomaps/raioz/commit/3661dd7f55757e9b479174604908a48da2c212d0))
* **up:** make --profile select services ([a16d910](https://github.com/ingeniomaps/raioz/commit/a16d910af6a369827284aec186a051d2515bea54))


### Bug Fixes

* **cli:** accept -- before the exec command ([367f4af](https://github.com/ingeniomaps/raioz/commit/367f4afcdef793134c9822f873291416b63636cc))
* **cli:** print the final error on stderr ([64d6e37](https://github.com/ingeniomaps/raioz/commit/64d6e37ac0d9727fb140af801bd9dfd92c079162))
* **cli:** report an invalid config in raioz hosts ([a1ab5fa](https://github.com/ingeniomaps/raioz/commit/a1ab5fae7718263a6a3dd38c15c0b9b24272b341))
* **health:** ignore services nobody asked to start ([5bb878c](https://github.com/ingeniomaps/raioz/commit/5bb878c9a2c8cf7ae3d01dab3e5f1ceb419dde61))
* **proxy:** keep live routes on a partial up ([36bef8f](https://github.com/ingeniomaps/raioz/commit/36bef8f7d4d7ac29d3ad7fed73f3a8371b428e2c))


### Documentation

* state what stays compatible from 1.0 ([b493725](https://github.com/ingeniomaps/raioz/commit/b493725c01d1e56e5172802aaeb8bf2e0def78af))


### Build

* **ci:** retire the .raioz.json gates ([27e750e](https://github.com/ingeniomaps/raioz/commit/27e750ec87601c2afce7462ecf81ee52e6c4e336))

## [0.17.0](https://github.com/ingeniomaps/raioz/compare/v0.16.3...v0.17.0) (2026-12-30)


### Features

* **proxy:** pin the caddy image and let it be set ([89d90d4](https://github.com/ingeniomaps/raioz/commit/89d90d4ec11bb7793ea92cec5029cdaa3e4cb0d2))


### Bug Fixes

* **detect:** stop taking vitest for a vite server ([6dfd646](https://github.com/ingeniomaps/raioz/commit/6dfd6468e24e0fff6c1c135e57a325ca212c1ece))
* **docker:** make podman work as the container runtime ([1acb768](https://github.com/ingeniomaps/raioz/commit/1acb76851e2ca812ef06f3549acf1ca1ee158c22))
* **proxy:** follow a port that moves on restart ([0cd2092](https://github.com/ingeniomaps/raioz/commit/0cd209209fd4cb42f7e30ded16cfb5b7d1504ca2))
* **proxy:** resolve projects that join a live proxy ([35b7de3](https://github.com/ingeniomaps/raioz/commit/35b7de3494a39ab4a6b84a931417139476ecb685))
* **proxy:** route to the port a container listens on ([b279125](https://github.com/ingeniomaps/raioz/commit/b279125741fdc8215c9d16c85694c577d6cd7bf0))
* **upcase:** apply config changes to what runs ([f26e96e](https://github.com/ingeniomaps/raioz/commit/f26e96e7bb54aa5f8dcbf79b551a474623d1d7e6))
* **upcase:** defer to siblings that run on the host ([337a88d](https://github.com/ingeniomaps/raioz/commit/337a88de9bda3f29daebb1f94074e59cbd82b51f))
* **upcase:** honor the host port a dependency declares ([3fb89f0](https://github.com/ingeniomaps/raioz/commit/3fb89f0b973a94d7efaa6653f8b50bd56c38e359))
* **upcase:** run each hook entry whole ([2477358](https://github.com/ingeniomaps/raioz/commit/2477358f5ca477341b9eaf2960c6d857f069274e))

## [0.16.3](https://github.com/ingeniomaps/raioz/compare/v0.16.2...v0.16.3) (2026-12-03)


### Bug Fixes

* **orchestrate:** recreate deps with lost compose ([6d4eb73](https://github.com/ingeniomaps/raioz/commit/6d4eb73017c4ec84c32e4da4c3e9b1dd53ee4322))

## [0.16.2](https://github.com/ingeniomaps/raioz/compare/v0.16.1...v0.16.2) (2026-10-04)


### Bug Fixes

* **app:** pass check before the first clone ([b1e6870](https://github.com/ingeniomaps/raioz/commit/b1e6870627f57b38510e7a05aa74508e0460bee4))
* **env:** translate the .env template messages ([e4b2ccd](https://github.com/ingeniomaps/raioz/commit/e4b2ccda733598ffbd4e0ac6119a799da39bce9e))
* **env:** write global.env's header in the UI language ([f2a3578](https://github.com/ingeniomaps/raioz/commit/f2a357802471e640e9530f67b651cc90e596811d))
* **git:** say what a failed clone needs ([e1026ef](https://github.com/ingeniomaps/raioz/commit/e1026ef8800fb42cbd0f0956e6e2510dd9602171))
* **orchestrate:** publish a Dockerfile service's port ([cc34b85](https://github.com/ingeniomaps/raioz/commit/cc34b85e26ddcccdc754fb75cb31ba18e7e1ff52))
* **upcase:** start without a network ([407e482](https://github.com/ingeniomaps/raioz/commit/407e48249e3c6bc8bc69e097af798a753650adf2))
* **validate:** accept ports on a git service ([a52be81](https://github.com/ingeniomaps/raioz/commit/a52be8112fd551701c849f4ab213a8044476b34d))


### Refactor

* remove code no command reaches ([835bf8b](https://github.com/ingeniomaps/raioz/commit/835bf8bc6d83c57e027dce16825fd35af57c32c5))


### Documentation

* describe gh and ssh auth as they work ([dfc17e9](https://github.com/ingeniomaps/raioz/commit/dfc17e9b63af3140a3e45aa2fa0aaf42003e19d5))
* replace Spanish words in English text ([8be2dcd](https://github.com/ingeniomaps/raioz/commit/8be2dcd7df40b600b2684748071d808213d33994))

## [0.16.1](https://github.com/ingeniomaps/raioz/compare/v0.16.0...v0.16.1) (2026-10-04)


### Bug Fixes

* **app:** list idle projects apart from active ([948f3e9](https://github.com/ingeniomaps/raioz/commit/948f3e9bebf37846711ee9e87acb5f3b92793c98))
* **app:** probe health on the proxy target ([92a6636](https://github.com/ingeniomaps/raioz/commit/92a66360614a3d0590e4aaa54c2b9b12622ebbde))
* **app:** show compose dependencies in check ([2212db5](https://github.com/ingeniomaps/raioz/commit/2212db5a21975997e8eee3fc0ec3c1eaff119a1c))
* **docker:** list every port of a folded range ([5236bbd](https://github.com/ingeniomaps/raioz/commit/5236bbdad9ff037b6b050ce0118953296ea853d2))
* **docker:** pull quietly when not on a terminal ([e3e6823](https://github.com/ingeniomaps/raioz/commit/e3e68235d315d43f841d220804cc3870b564ad3c))
* **host:** stop only raioz's processes, and wait ([4028cef](https://github.com/ingeniomaps/raioz/commit/4028cef68bf4567a55659a2a544d8ac5cb8b12a0))


### Documentation

* describe the service marker and health probe ([b9fdcb4](https://github.com/ingeniomaps/raioz/commit/b9fdcb4eb2716fb4af85e7790d39977e685127ab))

## [0.16.0](https://github.com/ingeniomaps/raioz/compare/v0.15.3...v0.16.0) (2026-10-04)


### ⚠ BREAKING CHANGES

* **cli:** `raioz migrate` writes raioz.yaml by default instead of .raioz.json.
* **app:** `down --all`, `down --conflicting`, `down --all-projects` and `up --exclusive` refuse to stop other projects without a terminal unless --yes is passed.
* **upcase:** `raioz up` no longer restarts host services that are already running. Use `raioz restart` to relaunch one.

### Features

* **config:** cap Dockerfile services with resources ([f07c9b6](https://github.com/ingeniomaps/raioz/commit/f07c9b6dbdd83222d2a0bd5093ec07cac1c5a085))
* **config:** cap memory and cpu with resources ([8946364](https://github.com/ingeniomaps/raioz/commit/89463646fd7acee746501b243ad7ff2e4f82b389))
* **config:** warn on system dirs mounted into a dep ([0a9165e](https://github.com/ingeniomaps/raioz/commit/0a9165eef5a1b382c35cb450228d3a1c10bf208a))
* **orchestrate:** cap host and compose services ([714ee36](https://github.com/ingeniomaps/raioz/commit/714ee365df22bf8842ebaa9358e32388ff893e70))
* **tui:** restart and stop host services ([21581e2](https://github.com/ingeniomaps/raioz/commit/21581e296a67eb4cdb9a43134db27534a4ae4049))


### Bug Fixes

* **app:** always drop generated dep files on down ([3640bc2](https://github.com/ingeniomaps/raioz/commit/3640bc2857cfde7e6eda8c3fd9fcca6f9d3076b9))
* **app:** drop workspace root state on down ([d057f31](https://github.com/ingeniomaps/raioz/commit/d057f315fc22902e7ecf4dcb922218715c60b855))
* **app:** fail volumes remove when nothing is removed ([159f440](https://github.com/ingeniomaps/raioz/commit/159f4404926f71e054fec29c368e1b19e9e604b5))
* **app:** keep init from overwriting a config ([4cc8a54](https://github.com/ingeniomaps/raioz/commit/4cc8a54f08863e9bf70fad4d34a02d1354ed54c1))
* **app:** keep running projects in clean --all ([a0065f3](https://github.com/ingeniomaps/raioz/commit/a0065f32a4fcf241076893254a643f89cd5960bc))
* **app:** let ci accept compose and sibling deps ([22e9392](https://github.com/ingeniomaps/raioz/commit/22e9392f400a2734fd6ed540383d4cec958168f8))
* **app:** list the live status of each service ([bdb2b16](https://github.com/ingeniomaps/raioz/commit/bdb2b1614e3b2c7f3d6973496a77b554a1691598))
* **app:** make dev swap the dependency for real ([bd65972](https://github.com/ingeniomaps/raioz/commit/bd659720146689fb24aac3a1f8ec8d724d20de2e))
* **app:** make restart --force-recreate recreate ([9586af0](https://github.com/ingeniomaps/raioz/commit/9586af070fe408d2048750689e65b7db7a1cf710))
* **app:** make restart, exec and logs exit honestly ([98c34b7](https://github.com/ingeniomaps/raioz/commit/98c34b79e2b47744b659ad60af2aa8dce5e5f78c))
* **app:** point volumes at the one a dependency mounts ([fd81e13](https://github.com/ingeniomaps/raioz/commit/fd81e13f689e2d1de15a7c4ff5d9b46f12a1ecef))
* **app:** print JSON for status --json ([c1cd198](https://github.com/ingeniomaps/raioz/commit/c1cd198c3ee65ba36b513a8bf08e6d5d2d0d5e74))
* **app:** print the env a service actually gets ([1026307](https://github.com/ingeniomaps/raioz/commit/10263071ee86f1e2873f3c02d579399c92ca9fe3))
* **app:** remove what down leaves on disk ([1e09b9c](https://github.com/ingeniomaps/raioz/commit/1e09b9c1cf2f4626956e9a566c1e5fb58329f5d3))
* **app:** report running workspace deps in status ([96a920a](https://github.com/ingeniomaps/raioz/commit/96a920a79be4950fc16b3cd9c9c4db77eee42494))
* **app:** report sibling-served deps as running ([e7bea8c](https://github.com/ingeniomaps/raioz/commit/e7bea8c5f515984a8e28b65a48f86c8e5134c931))
* **app:** report why a config failed to load ([6ee4d50](https://github.com/ingeniomaps/raioz/commit/6ee4d500ee08cc34123f50983ac01a86306aa662))
* **app:** resolve containers by label in every command ([c871fcd](https://github.com/ingeniomaps/raioz/commit/c871fcd0d49d80439cdd05c93d2c9bd6bac86a2f))
* **app:** restart host services detected by runtime ([4ff5bff](https://github.com/ingeniomaps/raioz/commit/4ff5bff2f06a35fef49a9ae9f19fbe2c262127a1))
* **app:** restart host services the way up does ([1fdad43](https://github.com/ingeniomaps/raioz/commit/1fdad438397910fdcd114152d66bb467638384b0))
* **app:** run stop commands in the service path ([f9758f5](https://github.com/ingeniomaps/raioz/commit/f9758f561420fd7be81f66e1e30554c0784196c8))
* **app:** say what is wrong in three edge cases ([f0313ab](https://github.com/ingeniomaps/raioz/commit/f0313ab286d6cec5433b6ddf0934f8717515d037))
* **app:** see port clashes and ask before stopping others ([faf114a](https://github.com/ingeniomaps/raioz/commit/faf114ac77ffed421c34a5e820b824325d18fca5))
* **app:** show a sibling dependency as running ([9803a11](https://github.com/ingeniomaps/raioz/commit/9803a119df086cde41afd018f8269bdb368a4bb1))
* **app:** show real container hosts in env ([7a9ed62](https://github.com/ingeniomaps/raioz/commit/7a9ed62248bfb3407f1fd2733554afa60f174b17))
* **app:** skip absent optional meta projects ([63c430d](https://github.com/ingeniomaps/raioz/commit/63c430d84a2b5547e3b2bd1585cefc3a545be404))
* **app:** surface unknown fields in check and lint ([23c8f11](https://github.com/ingeniomaps/raioz/commit/23c8f115b2acd29abb976a20ce5e8ebeda71a077))
* **app:** track a dependency promoted to the host ([ebd75d3](https://github.com/ingeniomaps/raioz/commit/ebd75d3ef62b2dc1305b24508f07e9af9e22fc9d))
* **clean:** prune only what raioz created ([c97ec9c](https://github.com/ingeniomaps/raioz/commit/c97ec9ce9b3d4a7d9ccd5438fdbdc03f0dbfd15d))
* **cli:** describe ci as what it runs ([e7231b8](https://github.com/ingeniomaps/raioz/commit/e7231b83ded2c55aeb0c683444d9a0af16a7e72e))
* **cli:** guard migrate yaml and drop legacy ports ([3cde7b8](https://github.com/ingeniomaps/raioz/commit/3cde7b8bb9cc93ae55248c7a95eef9ae6fdda83f))
* **cli:** let check and yaml lint read a meta config ([9c2752c](https://github.com/ingeniomaps/raioz/commit/9c2752c76d8ef899be4c72b01f3d729dc95c53a5))
* **cli:** migrate a compose file to raioz.yaml ([f682284](https://github.com/ingeniomaps/raioz/commit/f68228425dbb5ecfbe30eaa8e1a53e1af00df2cd))
* **cli:** print a hosts line for a published proxy ([5e07b91](https://github.com/ingeniomaps/raioz/commit/5e07b91f18ef61e1e409a8d41d3838a3d165e092))
* **cli:** reject a --lang raioz does not ship ([daa1e47](https://github.com/ingeniomaps/raioz/commit/daa1e470ba578bed5d37a8a1d9e2986752540bad))
* **cli:** resolve -p to the named project's config ([b145871](https://github.com/ingeniomaps/raioz/commit/b145871f678fd12bf6bd5f6df9f97fe492cb187d))
* **cli:** stop four commands from acting silently ([370a780](https://github.com/ingeniomaps/raioz/commit/370a7801c3bbb3598ca401b5d0a2138e92760650))
* **cli:** translate the remaining command help ([d7c1c0b](https://github.com/ingeniomaps/raioz/commit/d7c1c0bccab1a5320274e37f9e83383b11aa01cc))
* **cli:** tunnel a service on its declared port ([a771cfd](https://github.com/ingeniomaps/raioz/commit/a771cfd3bc3f0e6f9e5f5b9070d1b9e9b2eebe9b))
* **cli:** validate graph format and hosts entries ([3aa0971](https://github.com/ingeniomaps/raioz/commit/3aa0971197bc1c4b60ea6e981bb9d05e531e5b24))
* **compare:** read dependsOn and deps from raioz.yaml ([19348ca](https://github.com/ingeniomaps/raioz/commit/19348ca09cda89a6a0032310b5a07c42b4f9d987))
* **compare:** read publish and expose on deps ([77c0cd2](https://github.com/ingeniomaps/raioz/commit/77c0cd2e567678d8984c3909512122791122328e))
* **config:** generate publish/expose, not ports ([a0b7859](https://github.com/ingeniomaps/raioz/commit/a0b7859cccfe0399d14ae35ea01e1b636a5a5140))
* **config:** label command services as command ([2fe7dbc](https://github.com/ingeniomaps/raioz/commit/2fe7dbcd1c606dbe8a3ac472868d68aef916a9eb))
* **discovery:** give containers internal dep ports ([08662a5](https://github.com/ingeniomaps/raioz/commit/08662a59699139ab68fbb7db10391a1f4f27a9ff))
* **discovery:** inject the HTTPS URL the proxy serves ([5eca31d](https://github.com/ingeniomaps/raioz/commit/5eca31dc056998a4962de5b9528aaab357680ff6))
* **discovery:** read compose deps from their file ([72fc325](https://github.com/ingeniomaps/raioz/commit/72fc3255f1b08259e1e0ace8bcfd97b3c88d7b2a))
* **docker:** keep compose noise out of teardown ([baee479](https://github.com/ingeniomaps/raioz/commit/baee479a91ff9b79ac46850df8d602f2441c2108))
* **docker:** list only unused networks in dry-run ([e77d0ef](https://github.com/ingeniomaps/raioz/commit/e77d0effa62904e3cda44eff65840c6d14da933c))
* **docker:** remove anonymous volumes with containers ([4aea369](https://github.com/ingeniomaps/raioz/commit/4aea36985eb3177a19a77fc96f3a1b55551009d0))
* **env:** accept absolute env file paths ([f2f5bc3](https://github.com/ingeniomaps/raioz/commit/f2f5bc318b8a346ddeeb079307c54b15d6444f7c))
* **host:** honor quotes in command and stop ([7c8d09a](https://github.com/ingeniomaps/raioz/commit/7c8d09ac245a856044f1d3829dfaa6cfe7b4923f))
* **i18n:** keep lang and tunnels in the state dir ([feea42d](https://github.com/ingeniomaps/raioz/commit/feea42d2c2a1f40ad9088a6dd1d6d99ecf4460e3))
* **i18n:** let RAIOZ_LANG override the saved language ([799687f](https://github.com/ingeniomaps/raioz/commit/799687f974dea09f5917045e4f413820341aed4f))
* **i18n:** translate a second batch of messages ([1565f3b](https://github.com/ingeniomaps/raioz/commit/1565f3be89657ff317413e1fba4193b6def97084))
* **i18n:** translate hints, ports table, dashboard ([0a4d209](https://github.com/ingeniomaps/raioz/commit/0a4d209807291e76c772b16b2fc82b8b2d04ebd7))
* **i18n:** translate messages that skipped catalogs ([5cb77a8](https://github.com/ingeniomaps/raioz/commit/5cb77a850efccd126c8f02e900bee0403dac0da6))
* **i18n:** translate reports and loader warnings ([1696169](https://github.com/ingeniomaps/raioz/commit/1696169c295294c85f8ee131fd248efbd49c9f70))
* **ignore:** scope the ignore list to a project ([da8dd14](https://github.com/ingeniomaps/raioz/commit/da8dd14523f64cc2beb51e0ddd1d398e1a3d9e6f))
* **logging:** keep raw log lines off the terminal ([9054ce0](https://github.com/ingeniomaps/raioz/commit/9054ce0a4a5dca35cb37e89d2fc7e7e80eb42a41))
* **naming:** address workspace compose deps by live name ([0d44891](https://github.com/ingeniomaps/raioz/commit/0d44891417d1d917ef9c3c916543fb61e7c90df5))
* **naming:** keep the proxy dir inside the state dir ([f63bc18](https://github.com/ingeniomaps/raioz/commit/f63bc18998f1135a90dfd78392c66aaf97630f10))
* **orchestrate:** label named deps with their project ([ba99fab](https://github.com/ingeniomaps/raioz/commit/ba99fab5080d9b0a279f7f12e36d8b9c4719d64a))
* **orchestrate:** load env files for host services ([a1dd59a](https://github.com/ingeniomaps/raioz/commit/a1dd59a8cf7966d07457fadb0218a7c5e8e392c1))
* **orchestrate:** map host.docker.internal for compose deps ([157eb3b](https://github.com/ingeniomaps/raioz/commit/157eb3b5fe8e12e26b6306c3a7eb47513de6c8b9))
* **orchestrate:** namespace built images by project ([392acbf](https://github.com/ingeniomaps/raioz/commit/392acbf4b3200c213619e1bc409cc2d9a769473e))
* **proxy:** answer 404 for a host with no route ([e9b6ffe](https://github.com/ingeniomaps/raioz/commit/e9b6ffee413a4c66a585de51129955625fcecbb3))
* **proxy:** bind loopback and wait until listening ([792fd28](https://github.com/ingeniomaps/raioz/commit/792fd288c4afc1367ebff4be8766ce667c7b98a7))
* **proxy:** label the proxy data volume ([5950e8d](https://github.com/ingeniomaps/raioz/commit/5950e8d6890d4c269df4f4cfd2b09865f69ec801))
* **proxy:** wait for an answer, not a connection ([5563d89](https://github.com/ingeniomaps/raioz/commit/5563d89db083a36c24881694ec324738233e9bc2))
* **snapshot:** archive the volume a dependency mounts ([59465d1](https://github.com/ingeniomaps/raioz/commit/59465d145f7e6ed21d934bf7ef2335b08ec490d7))
* **snapshot:** copy volumes with containers stopped ([e9b9747](https://github.com/ingeniomaps/raioz/commit/e9b9747192238df19810124a0567307f1ab74a09))
* **snapshot:** stop containers during a restore ([1421c92](https://github.com/ingeniomaps/raioz/commit/1421c9247d9612f1a8a5df5b49fb7d8ac65f6d1d))
* **tui:** show the live state of every dashboard row ([f55a87d](https://github.com/ingeniomaps/raioz/commit/f55a87df1242fe45e5e7261963995e8720af659b))
* **tunnel:** keep the tunnel alive after the command ([d17af58](https://github.com/ingeniomaps/raioz/commit/d17af583edb1fcfec3aa6d39f94c1786d32e0088))
* **tunnel:** print the address bore really gives ([ecacf07](https://github.com/ingeniomaps/raioz/commit/ecacf0744ce6f52d7a585219efe68fb76e7cd272))
* **upcase:** check the proxy ports before starting ([ed2615c](https://github.com/ingeniomaps/raioz/commit/ed2615cb341c380c55977e3bc90065f5ae34da42))
* **upcase:** clone git services into their path ([9cf4b95](https://github.com/ingeniomaps/raioz/commit/9cf4b951f698e17f583566d48d8d2f8ba64f05fc))
* **upcase:** do not prompt when stdin is /dev/null ([3bf3de7](https://github.com/ingeniomaps/raioz/commit/3bf3de7be89b7967a3d59855b597b518bb67c0af))
* **upcase:** drop the network of a failed up ([84c434a](https://github.com/ingeniomaps/raioz/commit/84c434ac8c8de607f19dd63668a4999a1b9b4bd1))
* **upcase:** keep running host services on re-up ([9d35bd4](https://github.com/ingeniomaps/raioz/commit/9d35bd4af600dc8dd58d272d2c0d1acc8c68e9d4))
* **upcase:** name the raioz project holding a port ([a2cf91a](https://github.com/ingeniomaps/raioz/commit/a2cf91a69e96dd1836332ebd42db11756e065bb4))
* **upcase:** never relaunch running host services on up ([98ea6b3](https://github.com/ingeniomaps/raioz/commit/98ea6b3bba780f8534c7d6f143f6f79be92e95d7))
* **upcase:** publish the port the image listens on ([78db311](https://github.com/ingeniomaps/raioz/commit/78db3118e50d34d5bced72c925abc73470954dc8))
* **upcase:** reach container services on their port ([881a697](https://github.com/ingeniomaps/raioz/commit/881a697a3db11c57a5b2cb3fb39965939ddf0cf6))
* **upcase:** run a full down when leaving watch ([e59a66e](https://github.com/ingeniomaps/raioz/commit/e59a66efce73d4252151908cc5626ea047ba04c9))
* **upcase:** say what leaving --attach actually does ([bc8a867](https://github.com/ingeniomaps/raioz/commit/bc8a867cf7e21a7f7fdddec706d37ba1a13dd264))
* **upcase:** stop a service before re-cloning it ([03b5ae9](https://github.com/ingeniomaps/raioz/commit/03b5ae9df62378344e6625f876b15a9829ed70f3))
* **upcase:** stop dependencies on watch Ctrl+C ([3b20577](https://github.com/ingeniomaps/raioz/commit/3b20577e7b45645373a15741fce9634a07d6589f))
* **upcase:** validate the proxy address up front ([c0b4075](https://github.com/ingeniomaps/raioz/commit/c0b4075f1b0a13b9db20ad861d07c511990faf8e))
* **upcase:** warn when a git copy is on another branch ([df3642c](https://github.com/ingeniomaps/raioz/commit/df3642c4a2424a9091704b7a84cbd6a9bcb0cd90))
* **upcase:** warn when a host service cannot reach a dep ([7149e4e](https://github.com/ingeniomaps/raioz/commit/7149e4ea15901974f65e5e2d62ac5716013d4a7c))
* **workspace:** create state dirs only on write ([c552065](https://github.com/ingeniomaps/raioz/commit/c552065e2b547d9b31619eb0ac0bf88ec2c95628))


### Documentation

* **cli:** describe what check actually validates ([5e21333](https://github.com/ingeniomaps/raioz/commit/5e213335dab1007cd38eef056219ed7c3fe7a97d))
* describe resources on host and compose ([394da38](https://github.com/ingeniomaps/raioz/commit/394da38b54716eac3ff89dbe00132988147f137b))
* state behaviour in comments, not history ([2b4094e](https://github.com/ingeniomaps/raioz/commit/2b4094eca6cafb8ffcc87c775ec63bd713cfceaf))

## [0.15.3](https://github.com/ingeniomaps/raioz/compare/v0.15.2...v0.15.3) (2026-09-07)


### Documentation

* catch the docs up with what the code does ([a85745d](https://github.com/ingeniomaps/raioz/commit/a85745d7655072c15298f262eba49fe5f205f17e))

## [0.15.2](https://github.com/ingeniomaps/raioz/compare/v0.15.1...v0.15.2) (2026-09-07)


### Bug Fixes

* **state:** stop the global project map growing ([ca0efb6](https://github.com/ingeniomaps/raioz/commit/ca0efb6f2ff65b43ba7c6f27afda7725ce9b7cb2))

## [0.15.1](https://github.com/ingeniomaps/raioz/compare/v0.15.0...v0.15.1) (2026-09-07)


### Bug Fixes

* **cli:** stop printing every error twice ([bc628ac](https://github.com/ingeniomaps/raioz/commit/bc628aca26c18a8198a6db93900971535863b911))
* **i18n:** wire the help text that was translated ([335f8fc](https://github.com/ingeniomaps/raioz/commit/335f8fc0591d681704146c83b5eab64945ccd2d2))


### Documentation

* **ci:** document the post-release back-merge ([17697a0](https://github.com/ingeniomaps/raioz/commit/17697a082fc9144346368f9ee0be2dc82dc40217))
* **security:** state that raioz env shows values ([8a7e84b](https://github.com/ingeniomaps/raioz/commit/8a7e84bd839426ab05eb301ddac42689f6e814c1))

## [0.15.0](https://github.com/ingeniomaps/raioz/compare/v0.14.2...v0.15.0) (2026-09-07)


### Features

* **up:** probe declared health endpoints ([6092b28](https://github.com/ingeniomaps/raioz/commit/6092b28cd2a89b441bcfc58c30678746a23756ba))


### Bug Fixes

* **health:** report the project's real health ([96daee0](https://github.com/ingeniomaps/raioz/commit/96daee00aee5a3533f1920d67fb0d57b35174122))
* **tui:** make the dashboard report real status ([271c2db](https://github.com/ingeniomaps/raioz/commit/271c2dba30176626cc9bacfbd428c2a32d0d9b60))
* **up:** stop warning about unprobeable health endpoints ([9254f10](https://github.com/ingeniomaps/raioz/commit/9254f10848947191f9deed944eeff5b54df579b4))


### Refactor

* **docker:** shrink what the port carries ([f3c834d](https://github.com/ingeniomaps/raioz/commit/f3c834df5f2246bf73b96bd2dad9ad4d49b6da71))
* drop functions unreachable from main ([b0d47be](https://github.com/ingeniomaps/raioz/commit/b0d47beff0a713d4501a51e5eb5ff37775bec7e7))
* **host:** share the HTTP health probe ([0ca2710](https://github.com/ingeniomaps/raioz/commit/0ca2710c7698ec9090bf20fe683ac3140facd933))
* **init:** drop the JSON-era interactive init ([7bfdd5e](https://github.com/ingeniomaps/raioz/commit/7bfdd5ef0da871b2356cef473e96852cf840a5e0))
* **upcase:** drop the project.commands branch ([a5cc116](https://github.com/ingeniomaps/raioz/commit/a5cc1166c8a74148ff07a249fdbe57ac66dd245c))
* **upcase:** drop the workspace-merge corpse ([53b4807](https://github.com/ingeniomaps/raioz/commit/53b48076731dd6b739aa469c5786b8c4458ce52d))


### Documentation

* **adr:** fix ADR-044's premise about the TUI ([833374e](https://github.com/ingeniomaps/raioz/commit/833374e1c400c6543db11e889dcae51fc5268cde))

## [0.14.2](https://github.com/ingeniomaps/raioz/compare/v0.14.1...v0.14.2) (2026-09-06)


### Bug Fixes

* **status:** stop hiding a container crash loop ([767ae49](https://github.com/ingeniomaps/raioz/commit/767ae49b6e409ed019b368f2b03bcd4c18777b7a))


### Refactor

* **docker:** drop the dead status table path ([5268e39](https://github.com/ingeniomaps/raioz/commit/5268e39bf50ac1fa74adce83a143e871be76b0e3))

## [0.14.1](https://github.com/ingeniomaps/raioz/compare/v0.14.0...v0.14.1) (2026-09-03)


### Bug Fixes

* **app:** probe the port before reporting running ([f884cb7](https://github.com/ingeniomaps/raioz/commit/f884cb7098457d36b42c2726cdabb41cb6183230))
* **host:** run launcher scripts in the background ([2a45e2b](https://github.com/ingeniomaps/raioz/commit/2a45e2b9b42567211ea3c3bbca6970f92070b89c))
* **host:** write logs where raioz logs reads them ([350adac](https://github.com/ingeniomaps/raioz/commit/350adac4646dd83ef07cec018807fc1ed6bc76ce))


### Refactor

* **app:** drop the dead legacy status path ([ee2b675](https://github.com/ingeniomaps/raioz/commit/ee2b675220593671d703c24ac3bad5b6044423ba))

## [0.14.0](https://github.com/ingeniomaps/raioz/compare/v0.13.0...v0.14.0) (2026-08-17)


### Features

* **app:** make --all a workspace-wide down ([ba0285e](https://github.com/ingeniomaps/raioz/commit/ba0285eb39eeaa2baeb55ef95ff6997ddf0b2de6))
* **config:** add workspaceRoot boundary override ([410e70e](https://github.com/ingeniomaps/raioz/commit/410e70eded4ace1951891f8f9e85c4b4b4be5627))


### Bug Fixes

* **app:** honor --all and --prune-shared on proxy ([78ec287](https://github.com/ingeniomaps/raioz/commit/78ec287aa6eb395ee473fb1743da27ad53b5645a))
* **app:** keep routes of live launcher siblings ([c6c0d07](https://github.com/ingeniomaps/raioz/commit/c6c0d079c97841c43eaf66ae697007e13bd9369a))
* **app:** keep shared proxy for host-run siblings ([6c00f6c](https://github.com/ingeniomaps/raioz/commit/6c00f6c0b3909e01ce1e43eb51d5b91f51009c43))
* **config:** sort the yaml lint findings ([1b10436](https://github.com/ingeniomaps/raioz/commit/1b1043659db73b32557e6fdae9ef96a3864a052c))
* **docker:** honor RAIOZ_RUNTIME in compose ps and stats ([1c0f9bc](https://github.com/ingeniomaps/raioz/commit/1c0f9bc5b52c402e286bec97eb3d351b4e6bfc4c))
* **docker:** label the containers the legacy generator names ([d7ce9ce](https://github.com/ingeniomaps/raioz/commit/d7ce9cee5609fe08a99711d03e380b087000e24d))
* **errors:** stop blaming the Dockerfile on run ([b507eac](https://github.com/ingeniomaps/raioz/commit/b507eaca71a24ef5f0b679ce6bcbec537dc25891))
* **host:** exclude invoker chain from cwd sweep ([07cc7b9](https://github.com/ingeniomaps/raioz/commit/07cc7b926485d140eea7d8b2d8795d564766edd8))
* **host:** keep restarted daemon alive on CLI exit ([9483047](https://github.com/ingeniomaps/raioz/commit/9483047f27c20f3f66e0e93a78f64c2ab7e18319))
* **orchestrate:** reuse or clear stale containers ([1e80796](https://github.com/ingeniomaps/raioz/commit/1e807967e2acdd5a1948163e90a90f8846016776))
* **orchestrate:** stamp raioz labels on containers ([4d2b8a5](https://github.com/ingeniomaps/raioz/commit/4d2b8a5b7ad2d8f6d4660f408193510432162dd5))
* **production:** survive services without a docker block ([34f0d83](https://github.com/ingeniomaps/raioz/commit/34f0d835a9ec223152c4eef371cabf7d1480dfb8))
* **upcase:** keep PIDs of a partially failed up ([33966d5](https://github.com/ingeniomaps/raioz/commit/33966d5a0a454341057b5e09a914466bb301a51e))


### Refactor

* **app:** drop the legacy CI path ([268102c](https://github.com/ingeniomaps/raioz/commit/268102c38e1830c65e92ccd260722d73d18e1d7d))
* **docker:** delete the compose generator and its orphans ([cb81447](https://github.com/ingeniomaps/raioz/commit/cb814476c8b046c53a4ae6cd876b91106e7e668e))
* **upcase:** drop the unreachable legacy up branch ([888bacc](https://github.com/ingeniomaps/raioz/commit/888bacc47397027748baf3c27b38bf2ede453cac))
* **upcase:** drop unreachable portAllocs nil check ([5437641](https://github.com/ingeniomaps/raioz/commit/5437641fb6a15d99566fe6124d6d421072748fb4))


### Documentation

* correct the coverage section in ROADMAP ([4fe65f2](https://github.com/ingeniomaps/raioz/commit/4fe65f208e08ee0b2e222c8244e8861d94903229))
* document workspaceRoot boundary widening ([23b5bb0](https://github.com/ingeniomaps/raioz/commit/23b5bb0581723ca86256ec07d049d981c785d6e5))
* record cwd-sweep ancestor rule in ADR-025 ([021ac00](https://github.com/ingeniomaps/raioz/commit/021ac0050636dbe894300a923a5a5edd848a58e4))
* record host-run liveness rules in ADR-005 ([5637a23](https://github.com/ingeniomaps/raioz/commit/5637a233b531cd7e03eb7ecbd8d75bb6e1ef3d1d))
* record route-target liveness in ADR-005 ([2368092](https://github.com/ingeniomaps/raioz/commit/23680923ee58a5d8a27c81d793c9e0f6dc700924))
* record the label-stamping rule in ADR-001 ([0255c56](https://github.com/ingeniomaps/raioz/commit/0255c568e85db5bf68130d2081021bea90238818))
* stop claiming CI enforces the coverage gate ([e5831f2](https://github.com/ingeniomaps/raioz/commit/e5831f25e8be309d46c698d08296f7b9355f81ac))


### Build

* **ci:** gate coverage instead of just printing it ([668eda1](https://github.com/ingeniomaps/raioz/commit/668eda148bf30ef45ab36b37ef25c5efe83c4815))
* **ci:** run the CLI layering and config corpus gates ([a11f24e](https://github.com/ingeniomaps/raioz/commit/a11f24e68d75eed70c240f9c30eb7fca560db33d))
* **lint:** require every container creator to label ([edd8b71](https://github.com/ingeniomaps/raioz/commit/edd8b71d5bd006b7e80bb9f60f9659dc2fda0fe0))
* raise the coverage threshold to 74 ([1ae7cad](https://github.com/ingeniomaps/raioz/commit/1ae7cad9c96a6856f1a12b4a9809c2308c99516f))
* settle the coverage floor at 75 ([9024c1a](https://github.com/ingeniomaps/raioz/commit/9024c1ad1fe08b423c699d7ef114a0d1b0b89cf3))

## [0.13.0](https://github.com/ingeniomaps/raioz/compare/v0.12.0...v0.13.0) (2026-06-19)


### Features

* **app:** surface and prune stale shared-dep refs ([0b9a64b](https://github.com/ingeniomaps/raioz/commit/0b9a64b55925314a4ee8d3ebaf19cd312d42fa5e))
* handle stale shared-dependency refcount entries ([6f51d1f](https://github.com/ingeniomaps/raioz/commit/6f51d1fa715e5614c3b3a5704f0cf6649b634d7c))


### Bug Fixes

* **app:** avoid EOF crash on prompts in non-TTY ([a1d80cc](https://github.com/ingeniomaps/raioz/commit/a1d80cc8db5a27bd8e6fec77aa7f4aa1c6ca32a7))
* **app:** keep shared dep host port consistent ([0c89063](https://github.com/ingeniomaps/raioz/commit/0c89063e3edf5b23da8b87d215a929badaaf14f0))
* **app:** repair discovery for legacy-ports deps ([6a39c66](https://github.com/ingeniomaps/raioz/commit/6a39c66fba5cd798e37efe14c40c7409564d3ec4))
* **app:** repair discovery for legacy-ports deps ([b0d58bd](https://github.com/ingeniomaps/raioz/commit/b0d58bda92e40139898893acf575f9f2cff31652))
* **app:** shared-dep host ports, reuse & non-interactive up (020) ([5c0d6e2](https://github.com/ingeniomaps/raioz/commit/5c0d6e2fed9fe63c4203050c56429c90bf99ce6b))
* **app:** treat shared dep as reuse, not conflict ([8e97011](https://github.com/ingeniomaps/raioz/commit/8e9701155a5ee4f6bdda89463bc3a7ed813fdaa1))
* **proxy:** prune orphan route files on down ([f99708e](https://github.com/ingeniomaps/raioz/commit/f99708e378187a9fa5ba74abeb10839fc9b3ef7a))


### Refactor

* **app:** keep allocator off infra baseline ([575e9b2](https://github.com/ingeniomaps/raioz/commit/575e9b2c86b6f74efe7bc5fd7abab38bdae7bfba))


### Documentation

* add ADR-051 for shared dep host port ([a5c4026](https://github.com/ingeniomaps/raioz/commit/a5c40264e27f2550d3053d921c9db4f5d2e8bf83))
* document orphan route-file GC in ADR-005 ([0f576dd](https://github.com/ingeniomaps/raioz/commit/0f576ddee662812f64c198aa2561b258023d3389))
* record clean-time stale-ref GC in ADR-050 ([48db689](https://github.com/ingeniomaps/raioz/commit/48db689c042508428929e105b6ba56b88fe677b9))

## [0.12.0](https://github.com/ingeniomaps/raioz/compare/v0.11.2...v0.12.0) (2026-06-06)


### Features

* **app:** refcount shared deps for safe teardown ([cb9abd1](https://github.com/ingeniomaps/raioz/commit/cb9abd1d406302798e3687cb0e85d54b603cf11f))
* **proxy:** allow services to opt out of routing ([58d2343](https://github.com/ingeniomaps/raioz/commit/58d23434467244aff03c8553831e72f8d530c57d))


### Bug Fixes

* **app:** make shared-dep teardown actually work ([1158a0a](https://github.com/ingeniomaps/raioz/commit/1158a0abaec2b0656028b917270d5bee8827b715))
* **app:** tear down deps by compose project name ([f7778c2](https://github.com/ingeniomaps/raioz/commit/f7778c24f3cd7ab9ce2a7c308d5505d94ece23b1))
* **orchestrate:** prefix compose name by workspace ([3380484](https://github.com/ingeniomaps/raioz/commit/33804843046e84c95b5fe5baf28a609de2830bca))


### Documentation

* add ADR-050 for shared-dep refcount ([24631a9](https://github.com/ingeniomaps/raioz/commit/24631a964f5382e8672f854fc2eb1c1e6da4c5bb))
* fix a stale refcount comment and issue refs ([a4d353b](https://github.com/ingeniomaps/raioz/commit/a4d353b3728f9fbe04c6045db42e6615a9510b50))

## [0.11.2](https://github.com/ingeniomaps/raioz/compare/v0.11.1...v0.11.2) (2026-05-29)


### Bug Fixes

* **orchestrate:** align compose env with deps ([dc0c4b4](https://github.com/ingeniomaps/raioz/commit/dc0c4b46d6382db21b1beb8e1c749b01e1527a82))
* **orchestrate:** apply service env to container ([7ed00ad](https://github.com/ingeniomaps/raioz/commit/7ed00ad41d64e4f43d8ecf7ef13ebf5592f4782b))
* **proxy:** cover sibling domains in shared cert ([6270222](https://github.com/ingeniomaps/raioz/commit/62702222f4e094021732995c5724e0a0fcf6ed77))
* **proxy:** recreate on stale cert mount ([1fa7076](https://github.com/ingeniomaps/raioz/commit/1fa70762bedbbb3cd4e6e1f3da7a4c604a34fa95))
* **proxy:** scope stop and status to workspace ([922abc2](https://github.com/ingeniomaps/raioz/commit/922abc22b4722449c7cfb5aa1337de7438a9d221))

## [0.11.1](https://github.com/ingeniomaps/raioz/compare/v0.11.0...v0.11.1) (2026-05-24)


### Bug Fixes

* **app:** show logs for compose-backed services ([3340193](https://github.com/ingeniomaps/raioz/commit/33401930d2ec7882f259200bf58e4c133be864f2))
* **proxy:** keep HTTP redirect in mkcert mode ([7636498](https://github.com/ingeniomaps/raioz/commit/7636498453d5ab991a513160dc40d66ec05702bc))
* **proxy:** mint route FQDNs as mkcert SANs ([246273a](https://github.com/ingeniomaps/raioz/commit/246273a2a84ffc7092c92a88f6375a5f92cb30a2))

## [0.11.0](https://github.com/ingeniomaps/raioz/compare/v0.10.1...v0.11.0) (2026-05-23)


### Features

* **meta:** auto-clone bootstrap and remote-mode fallback ([45ad114](https://github.com/ingeniomaps/raioz/commit/45ad114d2845b94b205cb35f8b25a94456411592))


### Bug Fixes

* **config:** drop trailing colons from meta validation errors ([c9ff497](https://github.com/ingeniomaps/raioz/commit/c9ff497ff6667886f99b43aaab463a65304e1275))
* **config:** re-infer commands when runtime override changes runtime ([551d420](https://github.com/ingeniomaps/raioz/commit/551d420a0dd305916413601edf4589ba252052bd))
* **orchestrate:** emit volumes for image-mode dependencies ([dfc8256](https://github.com/ingeniomaps/raioz/commit/dfc82565f69a85575d73a4ccd1ef045d928b2ac4))
* **proxy:** sanitize both path separators in remote routes filename ([11417be](https://github.com/ingeniomaps/raioz/commit/11417be5e4ca44aa394f2ad78c0709210762c9fb))


### Refactor

* **meta:** route remote writer through infra/proxy adapter ([07ad0dd](https://github.com/ingeniomaps/raioz/commit/07ad0ddf58d00f0e0213133dd853aea172723d30))


### Documentation

* **changelog:** cede ownership of CHANGELOG.md to release-please ([b0c1c49](https://github.com/ingeniomaps/raioz/commit/b0c1c496ca2372a188c412fd3fb98cfad069f472))
* trim over-explaining comments ([33b2290](https://github.com/ingeniomaps/raioz/commit/33b2290865533cf07bfb46e88b5072639337addb))

## [0.10.1](https://github.com/ingeniomaps/raioz/compare/v0.10.0...v0.10.1) (2026-05-18)


### Performance

* **meta:** skip redundant sibling spawn for meta-completed projects ([3ee05b4](https://github.com/ingeniomaps/raioz/commit/3ee05b44c48901eca8fe42abc4faa3cf1336f6ae))


### Build

* **ci:** allow manual trigger of release-please ([3dae51d](https://github.com/ingeniomaps/raioz/commit/3dae51d144b84b7a84f132e449eac9477ef07f6d))
* **ci:** use RELEASE_PLEASE_TOKEN PAT ([25fae10](https://github.com/ingeniomaps/raioz/commit/25fae10bccf829ef799d4bc021c319ee8902a4e8))

<!--
  Releases below v0.10.1 were cut manually with hand-written entries.
  From v0.10.1 onward `release-please` owns this file end-to-end:
  - The Unreleased block is gone — release-please generates each
    versioned entry from conventional-commit subjects when a release
    PR opens. Contributors should NOT add prose here; instead use
    rich commit bodies (release-please reads the body for the
    BREAKING CHANGE footer and falls back to the subject for the
    bullet).
  - Past versioned entries below are preserved verbatim. Future
    versioned entries are appended automatically above them by
    release-please.
-->

## [0.10.0] - 2026-05-18

Ratchet graduation + ADR-038 closure. Three baselines (errorlint,
dual-flow, i18n-source) drained to zero in this cycle; the JSON
hard-error finally lands two releases after target; release-please
automation goes online. Theme: close out v0.9.0's deferred work
plus the long-tail ratchet debt that survived the architecture
review.

### Added

- **`release-please` automation.** Pushes to `main` open a release
  PR with a CHANGELOG entry generated from conventional commits;
  merging that PR creates the `v<X.Y.Z>` tag and fires the
  existing goreleaser pipeline. Configuration in
  `release-please-config.json` (release-type: go,
  `bump-minor-pre-major: true`, curated changelog sections);
  manifest in `.release-please-manifest.json`. The first release
  it auto-cuts will be v0.10.1+.
- **ADR-047 hygiene-rules catalog.** The two "Hygiene rule, no
  ADR — paired with issue NNN" entries in CLAUDE.md (host-gateway
  injection, atomic state writes) move into a discoverable ADR
  with the rationale, enforcement mechanism, and a threshold
  section for when a rule warrants a dedicated ADR vs the
  catalog. CLAUDE.md keeps the one-paragraph entries but each now
  links into `ADR-047 § H-N`.
- **`internal/testing/chaos/doc.go`.** Names the per-package
  vs cross-package test convention so a future contributor finds
  the policy without re-deriving it from existing tests.
- **Equivalence test for `defaultProxyIPLocal`.**
  `internal/app/meta_router_handoff_equivalence_test.go` pins
  `app.defaultProxyIPLocal` to agree with `proxy.DefaultProxyIP`
  for every documented input — the drift guard the inline comment
  in `meta_router_handoff.go` references. Test files are exempt
  from the ADR-029 import ratchet, so importing `proxy` here does
  not grow the baseline.
- **`naming.DepComposeProjectName`.** Canonical home for the
  docker compose project name used to scope dependencies (was
  `orchestrate.DepComposeProjectName`); the orchestrate package
  keeps a var-alias for backwards compat.

### Changed

- **`raioz up --audit-siblings` is now transitive.** Was direct-
  only (v0.8.2): the preflight scanned the consumer's immediate
  sibling deps and the meta router/sub-projects. Now a
  breadth-first walk keyed by absolute yaml path follows
  `project:` / `siblingProject:` recursively, so every sibling
  reachable from the run gets H1 secret scan + H2 path safety +
  H3 strict image pinning before any spawn. Cycles terminate via
  the visited set. Implementation: rewritten
  `internal/app/upcase/audit_siblings.go`. ADR-040 updated.
- **BREAKING: `.raioz.json` is no longer loaded** (ADR-038, v0.9
  graduation slipped to v0.9.0, finally landed here). `LoadDeps`
  returns a typed `*RaiozError` with code `ErrCodeLegacyJSONFormat`
  on any `.raioz.json` input. Message and suggestion both name
  `raioz migrate yaml`. Parser logic moves to
  `LoadDepsForMigration` — the only surface that still reads the
  legacy format, consumed by `raioz migrate yaml` and the
  read-only diagnostic scans in `config.dependency_assist` and
  `root.drift`. The v0.7/v0.8 once-per-process warning banner is
  gone; field-level deprecation warnings inside
  `config.deprecated` are unaffected.
- **`internal/proxy` lock + rename primitives migrated to
  `internal/fsutil`.** `proxy/workspace_lock.go` now calls
  `fsutil.FileLockExclusive` / `FileUnlock`;
  `proxy/routes_persist.go` calls `fsutil.RenameWithRetry`. The
  four per-OS files (`workspace_lock_{unix,windows}.go`,
  `rename_{unix,windows}.go`) are deleted — one source of truth
  per platform now lives in `fsutil`.
- **Dual-flow drain.** Five production readers
  (`down_orchestrated`, `upcase/docker`, `yaml_mode`, `validate`,
  `production/migrate`) migrate from `SchemaVersion == "2.0"`
  literal comparisons to `deps.SourceFormat == models.SourceFormatYAML`
  (ADR-039). The redundant `!= "1.0"` validation in
  `production/migrate.go` (provably dead given the writer) is
  removed. Test fixtures across 9 files now also stamp
  `SourceFormatYAML` alongside `SchemaVersion`.

### Refactor

- **Resolve Unix-shell skips in `internal/infra/exec` tests.**
  Nine tests guarded by `runtime.GOOS == "windows"` t.Skip() now
  live in `os_impl_unix_test.go` behind `//go:build !windows`;
  a new `os_impl_windows_test.go` covers the same surface with
  cmd.exe equivalents (`cmd /c exit`, `findstr "x*"` as the
  cat-substitute, `timeout` instead of sleep). ADR-030 Windows
  CI now exercises the wrapper on real Windows; Linux CI loses
  no coverage.
- **Strengthen `CheckWorkspacePermissions_Unwritable` test.**
  Was a no-assertion smoke that just called the function with
  `/root/...` and discarded the result. Now uses a `t.TempDir`
  + `chmod 0o500` to create a verifiable unwritable parent and
  asserts an error. Root-skip kept (POSIX chmod doesn't restrict
  root) with the rationale spelled out in the skip message.
- **`errorlint` baseline drained to zero.** 23 sites migrated to
  `errors.Is` / `errors.As` / `%w`. The custom `errors.As` shim
  in `internal/errors/format.go` is deleted — Go 1.13's stdlib
  `errors.As` covers the same surface, with zero external
  callers.
- **i18n-source baseline drained to zero.** 45 raw English
  literals in `output.Print*` calls across 19 files now route
  through `i18n.T()`. ~42 new keys land in `en.json` + `es.json`.
- **Five app-infra baseline entries drained** (ADR-029) via the
  new `internal/netutil` package. `CheckPortInUse`,
  `DefaultProxyIP`, `ValidateProxyIP`, and `IsNonHTTPImage` move
  to netutil; `DepComposeProjectName` relocates to `naming`;
  doctor's mkcert check inlines `exec.LookPath`. The duplicated
  `defaultProxyIPLocal` in `meta_router_handoff.go` (with its
  cross-package equivalence test) collapses now that the app
  layer can import netutil directly. Remaining 17 entries need
  port plumbing beyond the opportunistic scope.

### Fixed

- **`local_commands.HandleLocalProjectDown` switches to
  YAML-only.** Used `config.LoadDeps` directly; now uses
  `config.IsYAMLConfig` + `LoadDepsFromYAML` so JSON projects
  fail through to the caller's original error rather than the
  always-true `loadErr != nil` branch the hard-error created.
- **Sibling-probe no longer misses launcher-pattern containers.**
  Services whose `command:` shells out to make / docker compose
  create containers without raioz labels, so the label-based
  `docker.IsProjectActive` returned false even when the sibling
  was up. In meta-orchestrator mode the consumer then triggered a
  redundant recursive spawn that deadlocked against the existing
  container and timed out via `RAIOZ_META_SUB_TIMEOUT`. The probe
  now accepts variadic `fallbackContainerNames`; sibling-dispatch
  passes the `services.<n>.proxy.target` values harvested by the
  new `SiblingInfo.ProxyTargets` collector. Label probe stays the
  fast path; the name-based fallback only fires when labels return
  empty.
- **Meta runner no longer kills the previous sub's launcher when
  advancing.** `exec.CommandContext` defaults `cmd.Cancel` to
  `Process.Kill`, which fires whenever the bound ctx is canceled
  — including the normal-path `subCancel` deferred at the end of
  `runSingle`. The meta runner now overrides `cmd.Cancel` to
  invoke `Process.Kill` ONLY when
  `ctx.Err() == context.DeadlineExceeded`. The genuine
  `RAIOZ_META_SUB_TIMEOUT` case still kills hung sub-projects;
  normal `subCancel` becomes a no-op.
- **`cleanStaleHostProcesses` honours an in-flight launcher
  window.** When sub-project B's `raioz up` did a mode-A sibling
  spawn back into sub-project A (already up by the meta), the
  spawn's stale-host sweep read A's `.raioz.state.json` and
  killed the `make` PID — provoking the "Terminado" mid-deploy
  symptom the previous bullet was supposed to cover. The sweep
  now short-circuits when `state.LastUp` is within
  `host.LauncherWaitTimeout()` (default 60s) — that PID is
  in-flight, not stale. Regression test in
  `more_flows_test.go::TestCleanStaleHostProcessesSkipsRecentLastUp`.
- **Ports flock released before sibling dispatch.** The global
  ports flock used to wrap the entire `processOrchestration`
  body via `defer`. A `project:` dep that triggered a mode-A
  recursive `raioz up` (sibling spawn) would deadlock: the child
  process is a separate fd and flock is per-fd, so it waited on
  its parent forever. The lock is now scoped to a new helper
  `allocatePortsLocked` that releases as soon as port allocation
  + bind-conflict resolution finish — before any sibling dispatch
  can reach into the project graph.

### Internal

- `docs/RATCHETS.md` updated: three baselines marked
  "drained 2026-05-18 (v0.10.0)", app-infra annotated 20/22.
- ROADMAP.md "release automation" moves from Tentative-next to
  Shipped.
- Lint scripts (`lint-errorlint.sh`, `lint-dual-flow.sh`) patched
  to handle empty baselines under bash strict mode.

## [0.9.0] - 2026-05-18

Architecture-review batch: 27 issues closed across three review
passes, 6 new ADRs (041-046), 2 new internal packages
(`internal/fsutil`, `internal/testing/chaos`). No user-facing
BREAKING; one internal port (`ProxyManager`) already collapsed in
v0.6.0. Theme: pay down the concurrency, lifecycle and trust-boundary
debt that piled up between v0.5 and v0.8 while the headline features
shipped.

### Added

- **ADR-041 meta orchestrator** (`docs/decisions/041-meta-orchestrator.md`)
  — codifies what `MetaRunner` already does in v0.8: out-of-process,
  sequential, fixed per-sub failure matrix (`up` hard-fails on first
  non-optional failure; `down`/`status` are best-effort). The meta
  runner takes no workspace/project lock — each child takes its own.
  Env propagation is the public contract for sub-spawns:
  `RAIOZ_ROUTER_ACTIVE`, `RAIOZ_SIBLING_STACK`,
  `RAIOZ_CORRELATION_ID` are added; everything else inherits from
  `os.Environ()`.
- **ADR-042 certs stay at `~/.raioz/`** — TLS certs (ADR-003 layout)
  are intentionally NOT migrated to `RaiozStateDir()` (ADR-022).
  Co-located with mkcert's CAROOT in `$HOME`. ADR-022's "single
  source of truth" applies to raioz-owned runtime state; certs are
  tool-managed (mkcert) artifacts, out of scope.
- **ADR-043 multi-machine non-goal** — explicitly documents that
  multi-machine workspaces are out of scope for v1.0. raioz is
  single-host by construction (Docker network local,
  `host.docker.internal` discovery, per-machine state / locks /
  audit / certs). v2 candidate, no scheduled work.
- **ADR-044 TUI dashboard is observer-only** — `raioz dashboard`
  reads Docker + local state; never mutates, never spawns, never
  IPCs with other raioz processes. Interactive features
  (Stop/Restart/Promote buttons) require a separate ADR that
  addresses lock acquisition + concurrent-process coordination.
- **ADR-045 schema deprecation + removal markers** — config schema
  gains `deprecated:`, `removed:` and `replacement:` markers on
  `FieldMeta`. `ValidateRemoval` ratchet wired into
  `make check-since` so a field can't be removed without first
  passing through a deprecated release. Closes the gap where v0.6
  promoted `version:` to a warning gate (ADR-031) without a
  machine-checkable removal path.
- **ADR-046 runtime capability matrix** — Docker / Podman / nerdctl
  capability flags (`HostGatewayAlias`, `ComposeNetworkAlias`,
  `BuildkitDefault`, …) consolidated into one matrix in
  `internal/runtime/capability.go`; four call sites gated on
  `HostGatewayAlias` so nerdctl 1.x users no longer crash on the
  `host-gateway` magic value. New `RAIOZ_RUNTIME_CAPABILITY` env
  knob (parses `Name=bool` pairs, cached via `sync.Once`) lets
  nerdctl 2.x users opt back in without waiting for a version
  bump in raioz.
- **`internal/fsutil` package** — `WriteFileAtomic`,
  `RenameWithRetry` and `FileLockExclusive` cross-platform helpers.
  Six state writers (`project_state`, `global`,
  `workspace_preferences`, `service_preferences`, `ignore`,
  `workspace.SetActive`) migrated. Hygiene rule pinned in CLAUDE.md:
  every write under `RaiozStateDir()` or
  `<projectDir>/.raioz.state.json` MUST go through
  `fsutil.WriteFileAtomic` — a SIGKILL mid-write otherwise leaves a
  zero-byte or partial JSON that `LoadLocalState` cannot parse.
- **`internal/testing/chaos` package** — chaos tests for the new
  atomic-write contract (`atomic_write_storm_test.go`) and the lock
  helpers (`lock_contention_chaos_test.go`). N goroutines racing on
  the same key never produce a partial file or a torn lock.
- **`raioz doctor --print-spawn-env`** — prints the env subset that
  raioz forwards to sibling / meta sub-spawns. Pairs with the
  protocol-package centralization of `RAIOZ_ROUTER_ACTIVE` /
  `RAIOZ_SIBLING_STACK` / `RAIOZ_CORRELATION_ID` so contributors
  can audit the contract without grepping for env reads.
- **`services.<n>.runtime:` schema field** — explicit per-service
  runtime override. Strict-validated against the detector's runtime
  set; failed values surface with the candidate list in the error.
  Pairs with corpus fixture `036-runtime-override.yaml`.
- **`RAIOZ_LOCK_STALE_AGE` env knob** — overrides the 30-minute
  stale-lock threshold. Needed for CI runners with slow disks or
  for developers who run `raioz up` then leave for lunch with the
  workspace lock held during a long-running watch.
- **`RAIOZ_ROUTER_ASSIGNED_IP` meta→router env handoff** — meta
  runner computes the first consumer's subnet, derives the
  workspace-default proxy IP, and injects it into the router
  sub-up's env. Router projects that need a deterministic edge IP
  (multi-workspace parallel runs with `proxy.publish: false`) now
  get it for free without each project re-deriving the math.

### Changed

- **TUI dashboard polls batched** — `internal/tui/subscriptions.go`
  rewrote the per-service docker fork into two batched forks per
  tick (one `docker ps` + one `docker stats`). Dashboards with
  ≥10 services no longer thrash the daemon.
- **Audit log rotation is now flock-protected.** Concurrent raioz
  processes that hit the 10 MiB rotation threshold at the same
  moment used to clobber each other's rotated file; rotation now
  takes `naming.AuditLockFile()` via `fsutil.FileLockExclusive`.
  Regression covered by `TestLogWithContext_ConcurrentWritersNoLoss`.
- **Port allocator takes a global flock.** Previously two raioz
  processes racing on `raioz up` could pick the same free port
  between scan and bind; allocator now takes
  `naming.PortsLockFile()` for the scan+reserve critical section.
- **`dev` / `restart` / selective-`down` now acquire the workspace
  mutator lock** to match the up/down/clean paths. New
  `lock_helpers.go` shares the acquisition surface with `upcase`
  via `protocol.IsRecursiveSiblingSpawn` so mode-A sibling spawns
  (ADR-008) don't self-deadlock when their pre/preUp hooks shell
  back into raioz.
- **Sibling-lock guard extracted to `protocol`.**
  `acquireWorkspaceMutatorLock` (upcase) and the new
  `lock_helpers.go` (app) both read the `RAIOZ_SIBLING_STACK` env
  var through one source of truth — `protocol.IsRecursiveSiblingSpawn`.
  Fixes a deadlock when a `pre:` or `preUp:` hook (ADR-024) called
  `raioz restart`/`raioz down` from within a mode-A spawn.
- **Schema validation surfaces deprecation + removal warnings.**
  YAML fields tagged `deprecated:` print a warning with the
  replacement key; `removed:` hard-errors with a pointer to the
  release that dropped them. Wired into the load pipeline; no
  config-file changes required.
- **`errorlint` baseline drained by 1.** `b7c97a7` migrated the
  last error site in `internal/orchestrate/dockerfile_runner.go`
  to `errors.Is` + wrapping; `scripts/errorlint-baseline.txt`
  loses its first entry. The remaining 24 entries drain as call
  sites get touched.
- **Comment hygiene sweep.** 49 issue refs scrubbed from code
  comments across 33 files. Memory rule pinned: ADR refs stay in
  code, issue refs go to PR / changelog scope only.

### Fixed

- **State writes are atomic.** All six raioz-owned state files
  (`project_state.json`, `global.json`,
  `workspace_preferences.json`, `service_preferences.json`,
  `ignore.json`, `workspace/active.json`) now write through
  `fsutil.WriteFileAtomic` — temp file in the same directory, fsync,
  rename. A SIGKILL mid-write no longer leaves a zero-byte JSON
  that wedges the project until manual `rm`. Closes issue 034.
- **Compose runner injects `host.docker.internal:host-gateway`.**
  The compose overlay matched the dockerfile / image / proxy
  runners' invariant (CLAUDE.md "every runner that owns a container
  injects host-gateway") but had silently drifted; closes the gap
  where compose services on Linux without Docker Desktop couldn't
  reach the host bridge.
- **`dockerfile_runner` host-gateway is now capability-gated.**
  Pairs with ADR-046: nerdctl 1.x rejects the `host-gateway` literal
  as an unknown special value and refuses to start the container;
  the runner now skips the injection when the active runtime lacks
  `HostGatewayAlias` and falls back to the bridge default.
- **Notify-send / osascript timeout.** Desktop-notification helpers
  used to block forever on a hung notification daemon, freezing
  `raioz up` past the visible "ready" line; both calls now run
  under `exec.CommandContext` with a 2-second deadline.
- **Doctor's environment check surfaces typos.** Duration env vars
  (`RAIOZ_LAUNCHER_TIMEOUT=60` without the `s` suffix) used to fall
  back silently; `durationFromEnv` now warns once per (process,
  var) via `sync.Map` dedup, and `raioz doctor::checkEnvironment`
  enumerates the known duration env vars + flags any that parse to
  a fallback. Per ADR-035, new duration env vars MUST appear in
  `host.KnownDurationEnvs()` or they inherit the silent-fallback
  bug.
- **Chaos-test assertion fixed.** A copy-paste
  `errors.Is(err, errors.New("any"))` (always false — `errors.New`
  returns a fresh pointer) replaced with proper `defer / recover`
  for the panic path.

### Internal

- **6 new ADRs** land alongside the implementation they describe
  (041, 042, 043, 044, 045, 046). Cross-references added to the
  invariants section of `CLAUDE.md` so each rule is one click from
  its rationale.
- **Three review passes recorded.** First pass surfaced 11 findings
  → all closed → second pass surfaced 7 → all closed → third pass
  surfaced 4 (including the sibling-lock deadlock above) → all
  closed. Reviewer transcripts archived locally; not committed.
- **Deferred to v0.9.1** (third-pass `Notable`, NOT blocking):
  migrate `internal/proxy/{workspace_lock_*,rename_*}.go` to
  `internal/fsutil`; move `defaultProxyIPLocal` to
  `internal/protocol/` (or add cross-package equivalence test);
  ADR-047 "hygiene rules without dedicated ADRs" catalog;
  `doc.go` for `internal/testing/chaos` naming the per-package vs
  cross-package test convention.

## [0.8.3] - 2026-05-16

### Fixed

- **`raioz down` (single-project) no longer leaks grandchild
  processes.** The single-project stop path sent SIGTERM only to
  the tracked PID and relied on `process.Wait()` as the barrier —
  but `Wait` returns `ECHILD` immediately on a non-child PID, so
  the documented 5-second deadline never fired AND launchers that
  fork a worker into the same process group (the classic
  `bun run dev` → `node next dev` → `next-server` chain, or any
  `sh -c 'cmd & wait'` wrapper) left the worker alive holding the
  listening port. The next `raioz up` then crashed with
  `EADDRINUSE` and the user had to `pkill` manually.
  - `host.StopServiceWithCommandAndPath` now calls
    `KillProcessTree` (group SIGTERM on Unix, `taskkill /T` on
    Windows) plus a direct SIGTERM fallback for legacy / test
    spawns without a group, polls `IsProcessAlive` against a real
    deadline, and escalates to `ForceKillProcessTree` +
    `os.Process.Kill` on timeout. The orchestrated meta-down,
    selective down and restart paths already had this; this fix
    closes the last divergent path.
  - `down_host.go::stopHostProcesses` now also calls
    `sweepLauncherOrphans` after every host stop, mirroring the
    sibling paths so daemons that double-fork into a new session
    (vite, esbuild, nx daemon) are cleaned up by cwd. Linux-only
    sweep; no-op elsewhere.
  - Regression covered by a new `TestStopServiceWithCommandKillsProcessGroup`
    that reproduces the `sh -c 'sleep 60 & wait'` tree and
    asserts the grandchild dies post-stop. Caught by issue 019
    against `globex/ui/web` (Next.js 16 dev).

## [0.8.2] - 2026-05-16

### Added

- **`--router-off` now overrides an inherited
  `RAIOZ_ROUTER_ACTIVE=1` in project mode.** Previously the flag
  was meta-only: it controlled whether the meta runner stamped the
  env var on consumer sub-ups. A consumer invoked directly with
  the var still leaked into its environment would silently skip
  the bundled Caddy. Project mode now also honors the flag, so
  `raioz up --router-off` recovers the bundled Caddy after a meta
  exit. Threaded through `UpOptions` → `upcase.Options` →
  `processOrchestration` → `maybeStartProxy`.
- **`raioz up --audit-siblings` opt-in preflight.** Runs ADR-036
  hygiene gates (H1 secret scan, H2 path containment, H3 image
  pinning) against every sibling-dep / router-project yaml before
  spawn. Off by default — transitive trust stays the documented
  v0.7+ policy; CI and paranoid setups get the escape hatch.
  Implementation: `config.AuditYAMLStrict`,
  `upcase.auditSiblingYAMLs`, meta-side `auditMetaTargets`.
- **`MetaRunner.Up/Down/Status` emit lifecycle audit events.**
  Start fires before any sub spawns; complete is deferred so every
  return path (success, partial failure, panic-after-recover)
  closes the pair with status + duration + error. Per-sub failures
  and optional skips also record their own audit entries so a meta
  run is greppable in `audit.log` next to project-mode runs.

### Fixed

- **`internal/docker` daemon-down detection covers podman and
  nerdctl.** `wrapDaemonError` previously only matched Docker
  prose, so podman 4.x/5.x and nerdctl 1.x/2.x users got a raw
  exec failure instead of the typed
  `interfaces.ErrDaemonUnreachable` the app layer expects.
  Fixtures cover the new substrings (`podman.sock`,
  `containerd is not running`, `containerd.sock`).
- **`HostRunner.Start` no longer SIGKILLs slow launchers on clean
  raioz exit.** `exec.CommandContext` bound the child to cobra's
  signal context; every clean `raioz up` cancel reaped launchers
  like `make start` mid-build. Plain `exec.Command` plus an
  explicit `ctx.Done` case during the settle window decouples the
  long-running child while keeping SIGINT handling intact.
- **`lock.replaceStaleLock` differentiates a live-PID racer from a
  PID-reused dead racer.** A second raioz with a live PID planting
  between `Remove` and re-`OpenFile` now surfaces the actionable
  "concurrent acquire" message; a dead-PID re-grab (PID reuse by
  an unrelated process) keeps the generic "after cleaning stale
  lock" wrap. A `afterStaleRemoveHook` test hook exercises both
  branches deterministically. Strings routed through `i18n.T()`.
  Follow-up (`c13ee3c`, post go-quality + security review):
  the hook is now mutex-guarded so concurrent `go test -race -count`
  runs don't trip the race detector, and the "after stale cleanup"
  error wraps the underlying fs error with `%w` so callers can
  `errors.Is()` down to the cause.
- **`lock.isProcessRunning` works on Windows.** The previous
  `process.Signal(syscall.Signal(0))` probe returned
  `ERROR_CALL_NOT_IMPLEMENTED` on Windows — every live PID was
  reported as dead, so a concurrent racer fell through to the
  generic stale-cleanup error instead of "concurrent acquire".
  Split into `process_unix.go` (FindProcess + Signal(0)) and
  `process_windows.go` (`OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION)`
  + `GetExitCodeProcess == STILL_ACTIVE`). Caught by the ADR-030
  Windows CI gate against PR #60 (`54438fa`).
- **`streamPrefixed` survives sibling log lines > 64 KiB.**
  Previously the default `bufio.Scanner` buffer truncated single
  JSON / stack-trace lines silently. The cap rises to 16 MiB and a
  `Warn` on `Scanner.Err()` surfaces any future truncation.
- **`spawnSibling` deadline branch names `RAIOZ_SIBLING_TIMEOUT`.**
  The end-to-end timeout error now points the operator at the
  knob to turn instead of a bare "timed out" message. Error
  strings for the sibling spawn path (cycle / start / timeout /
  run-failed) routed through `i18n.T()`.

### Refactor

- **`RAIOZ_CORRELATION_ID` migrates to `internal/protocol`.**
  Joins `RouterActive` and `SiblingStack` so every parent→child
  env var raioz uses lives in one place. `internal/logging.
  CorrelationIDEnv` keeps a const alias for pre-protocol callers;
  both names resolve to the same compile-time literal so producer
  and consumer can't drift.
- **Meta dispatch strings + options cleanup + `resolveBinary`.**
  Banner, summary rows, and error messages now route through
  `i18n.T()`. `MetaDispatchOptions` collapses into
  `app.MetaUpOptions` so a new knob lands in one place.
  `MetaRunner.resolveBinary` prefers `os.Executable()` with
  `filepath.Abs(os.Args[0])` fallback — dev builds invoked as
  `./raioz` now survive `runSingle`'s `cmd.Dir = sub-project`.
  A `newMetaRunner` package-level factory in `cli/meta_dispatch.go`
  lets tests inject `Binary` without monkey-patching `os.Args[0]`.
  Follow-up (`779507b`, post review): `resolveBinary` now refuses
  the fallback under `go test` via `testing.Testing()`, turning a
  silent recurse-into-the-test-runner footgun into an explicit
  error that forces tests to set `m.Binary` upfront.
- **`metaProjectYAMLPath` uses `filepath.Join`.** Replaces the
  string-concat-with-`os.PathSeparator` form so the path stays
  correct on Windows under the ADR-030 CI gate (`d53755e`).
- **Comment hygiene pass across the release.** Dropped ephemeral
  issue references from code comments (ADR refs stay; issue
  numbers move to PR / changelog scope), condensed doc comments
  that restated the diff, and replaced a hand-rolled `fmtPID`
  helper in `host_runner_test` with `strconv.Itoa`. Net −44 lines
  across 18 files; no behavior change (`3aec158`).

### Documentation

- **ADR-023 § Degraded mode.** Documents why
  `down --force-state-cleanup` relaxes the
  state-mirrors-reality invariant when the Docker daemon is
  unreachable: the container teardown can't run, the operator has
  opted in, and `forceOfflineCleanup` removes state files +
  emits a warning naming the `com.raioz.project=<name>` label
  filter so orphans can be cleared manually once the daemon is
  back.
- **`docs/SECURITY.md` § Meta env inheritance.** Names the four
  sub-spawn points that inherit the operator's full env (`pre:`
  hook, sibling spawn, custom `stop:`, meta `runSingle`), warns
  that `AWS_*` / `GITHUB_TOKEN` etc leak unfiltered, and
  recommends `env -i HOME=$HOME PATH=$PATH RAIOZ_HOME=$RAIOZ_HOME
  raioz up` for CI / untrusted yamls.
- **`--audit-siblings` scope note.** SECURITY.md and the CLI flag
  help spell out that the gate is one-hop only: it scans the
  current run's direct sibling / router yamls but the flag does
  not propagate to recursive child spawns, so a sibling's own
  siblings get only H1/H2 (no H3 escalation). Transitive preflight
  is tracked for a follow-up release (`206fffc`).
- **`docs/RATCHETS.md` + `internal/app/flow.go`.** A
  `TODO(ADR-038)` at the top of `flow.go` marks the v1.0 cleanup
  site for the legacy JSON loader; the ratchets table cross-links
  back so anyone reading the baseline lands on the file when the
  loader is finally removed.

## [0.8.1] - 2026-05-15

### Fixed

- **`raioz down --project <name>` no longer panics outside the
  project directory.** The fall-through path from the `SelectFlow`
  legacy branch left `stateDeps` nil; `down.go:198` then
  dereferenced `stateDeps.Project.Name`. Now guards the success
  message and the network-in-use logging behind a nil check,
  falling back to the CLI-resolved `projectName`. Caught by the
  `go-quality-reviewer` audit of v0.8.0.
- **`internal/lock` differentiates concurrent races from
  unremovable stale locks.** After evicting a PID-dead or aged-out
  lock, if the re-acquire fails with `os.IsExist` the helper now
  re-reads the new lock's PID and reports `"another raioz process
  acquired the lock concurrently"` instead of the generic "after
  cleaning stale lock" message. Filesystem-level failures keep the
  original wrapped error so the cause stays in the chain.

### Refactor

- **`MetaRunner` user-visible strings route through `i18n.T()`.**
  The `=== [UP|DOWN|STATUS] <project> ===` banner and the two
  optional/best-effort warning lines bypassed both the catalog and
  the i18n-source ratchet (they were dynamic `fmt.Sprintf` calls
  the ratchet does not catch). New keys `meta.banner`,
  `meta.banner_optional`, `meta.optional_failed`,
  `meta.sub_error_continuing` in en + es.

### Documentation

- **`docs/RATCHETS.md`** indexes the four shrinking-baseline
  ratchets (i18n-source, app-infra-imports, dual-flow, errorlint)
  with their target-zero ADR and current size. Future ratchets
  must publish a target — a baseline without one is permanent
  drift in disguise.
- **`docs/LOCKS.md` § Meta runner sits outside both locks** —
  documents that the meta runner takes neither the project nor
  the workspace lock, so a SIGKILL relies on Pdeathsig
  (`host.AttachPdeathsig`) on Linux and the 24h project-lock age
  cap as the cross-platform floor.
- **ADR-037 § Implementation status** updated to name the four
  shipping commits, including the E2E integration test that the
  earlier write-up listed as "deferred follow-up".
- **ADR-037 ↔ ADR-040 cross-referenced.** ADR-037 now carries a
  Trust subsection pointing at ADR-040 and noting the router is
  strictly more trusted than mode A (mandatory, no mode-B
  parallel). ADR-040 enumerates the three transitive-trust
  surfaces (`dependencies.<n>.project`,
  `dependencies.<n>.siblingProject` + `image:`, `router.project`)
  so SECURITY.md only needs one anchor.
- **ADR-038 couples v0.8 SchemaVersion removal with the JSON
  loader cut.** Once the loader hard-errors, every `LoadDeps`
  returns `SourceFormatYAML`; migrating the 5 remaining
  dual-flow entries independently would silently delete their
  YAML branch. The ADR's Timeline now states the two ship
  together.

### Refactor

- **Typed `interfaces.ErrDaemonUnreachable`** replaces the
  substring scan in the app layer. The docker adapter
  (`internal/docker/daemon_error.go`) owns the CLI-prose →
  sentinel translation; `app/down_offline.go::isDockerUnreachable`
  is now a one-liner `errors.Is(err, interfaces.ErrDaemonUnreachable)`.
  Aligns with ADR-029 — the app layer no longer reads docker
  stdout strings. `IsProjectActive` switched to `CombinedOutput`
  so the adapter sees the daemon-down message that lives on
  stderr.
- **`RAIOZ_ROUTER_ACTIVE` lives in `internal/protocol`** so the
  meta producer and the upcase consumer can no longer drift on
  the literal. New `protocol.RouterActive` const; the local
  copies in `internal/app/meta.go` and
  `internal/app/upcase/router_env.go` are gone. Future
  parent→child env-var contracts (e.g. `RAIOZ_SIBLING_STACK`)
  can move here too.
- **`envshow.go` reads `SourceFormat`** (one entry off the
  dual-flow baseline). `deps.SchemaVersion == "2.0"` was the
  easiest of the 5 inline readers to migrate cleanly because
  the branch only gates discovery-var resolution. Baseline now
  at 5 entries; target 0 by v0.8.

### Fixed

- **Meta runner now wires `Pdeathsig` on its sub-processes**
  (architecture review of v0.8.0). `MetaRunner.runSingle` shelled
  out to router + consumer raioz instances without setting
  `Pdeathsig`, so a SIGKILL on the meta parent orphaned the whole
  tree — each child still holding its own project lock,
  potentially mid-`docker compose up`. The Pdeathsig wiring moved
  from `internal/app/upcase/sibling_spawn_*` to
  `internal/host.AttachPdeathsig`; both call sites (sibling spawn
  + meta runner) now share it. Linux + non-Linux tests pin the
  wiring at both packages.

## [0.8.0] - 2026-05-15

### Added

- **Replaceable edge router** (ADR-037, issue 066). Workspaces
  can declare `router.project: ./gateway` in a meta config to
  swap raioz's bundled Caddy for a sibling raioz project that
  owns edge routing. The router project comes up first
  (non-optional, abort-on-fail), consumer sub-ups see
  `RAIOZ_ROUTER_ACTIVE=1` and skip their bundled Caddy via the
  new `maybeStartProxy` gate, and `raioz down` tears the
  router down last. `raioz up --router-off` bypasses the
  branch for debugging. V1 ships without a service-discovery
  contract from raioz to the router — the router owns its own
  templates. New corpus fixture `21-router.yaml`, 9 unit tests
  (`meta_router_test.go` + `router_env_test.go`), end-to-end
  CI gate via `scripts/integration-test-router.sh` (push-only).
  Documented in `docs/CONFIG_REFERENCE.md § Router project` and
  the README "Bring your own edge" section.
- **`.raioz.json` deprecation banner** (ADR-038, issue 068). The
  JSON loader now emits a loud one-shot warning the first time
  it runs in a process: "`.raioz.json` is deprecated — run
  `raioz migrate yaml` to convert. Support is removed in v0.8."
  The banner fires through `sync.Once` so a repo with multiple
  JSON-shaped sub-projects sees the message once per `raioz`
  invocation instead of once per scanned dir. The published
  timeline (v0.7 warning → v0.8 hard-error → v1.0 loader
  deletion) unblocks issue 069 (`isYAMLMode` dual-flow
  consolidation).
- **`Deps.SourceFormat` discriminator** (ADR-039, issue 070).
  A typed `SourceFormat` enum (`"yaml"` / `"legacy-json"`) is
  now stamped at every loader site (yaml bridge, json loader,
  auto-detect, test helpers, migrate) and preserved in every
  clone (filter-by-profile, feature-flag filter, ignore filter,
  workspace-project-conflict merge). `isYAMLMode` reads the new
  field; `SchemaVersion`'s magic literals (`"1.0"` / `"2.0"`)
  remain in seven inline call sites until issue 069 collapses
  them through `SelectFlow`. SchemaVersion is scheduled for
  removal in v1.0.
- **`SelectFlow` helper + dual-flow ratchet** (issue 069). New
  `internal/app/flow.go` centralizes the YAML/legacy-JSON
  branching that was duplicated inline across inspection
  commands. `raioz down` migrated as the proof-of-pattern;
  remaining six readers stay on the inline check and are
  tracked in `scripts/dual-flow-baseline.txt`. The
  `make check-dual-flow` ratchet fails on new readers and lets
  existing ones leave the baseline as they migrate. Target: all
  entries gone by v0.8 alongside the JSON loader removal.

### Changed

- `internal/infra/config/loader_impl.go::LoadDeps` no longer
  appends `.raioz.json is deprecated...` to the warnings slice —
  the message is now a direct `output.PrintWarning` at the
  loader source, deduped per process (ADR-038).

### Fixed

- **`raioz logs <svc>` returned 0 bytes for Dockerfile-runtime
  services** (issue 077). `DockerfileRunner.Logs` was wiring
  `cmd.Stdout` to the (always-nil) `Stdout` field of a freshly
  constructed `exec.Cmd`, so every byte from `docker logs` was
  discarded. Now wires to `os.Stdout` / `os.Stderr` the way the
  host runner does. New regression test pins the capture.

### Security

- **`install.sh` verifies the SHA-256 checksum of the downloaded
  archive** before extracting (issue 081). Previously the
  installer ignored the `checksums.txt` that goreleaser already
  publishes with every release. A poisoned tarball would have
  installed silently. The installer now fetches `checksums.txt`,
  finds the exact-name entry for the archive, and hard-fails
  on missing/mismatched checksums. `scripts/test-install.sh`
  exercises match / missing / mismatch / substring-poisoning
  cases; wired into `make check-install` and CI lint.

### Refactor

- **Caddyfile routes are sorted by hostname** (issue 074).
  Map iteration order in Go is randomized; without sorting the
  Caddyfile differed between runs with identical inputs.
  `loadAllProjectRoutes` already sorted projects and
  `HostsLine` already sorted hostnames — this closes the
  intra-project gap. New `TestGenerateCaddyfileContent_Deterministic`
  pins it.
- **`raioz proxy status/stop` now i18n-aware** (issue 084).
  `fmt.Println("Proxy is not configured")` and friends used to
  bypass both `output.Print*` and the i18n catalog, so
  `--lang es` rendered mixed English/Spanish. Migrated the
  three hardcoded strings to `output.PrintInfo` /
  `PrintSuccess` with new i18n keys (`proxy.not_configured`,
  `proxy.status_running`, `proxy.status_stopped`). The other
  CLI files flagged by the issue (env / tunnel / check) print
  structured data rows that intentionally bypass i18n; left
  as-is.
- **`errorlint` ratchet enabled** (issue 083, paso 1). Existing
  25 violations (`%s`-formatted errors, `==`/`!=` against
  errors, type-asserting raw errors) are pinned in
  `scripts/errorlint-baseline.txt`. New violations fail
  `make check-errorlint`; entries leave the baseline as call
  sites migrate to `%w` / `errors.Is` / `errors.As`. Wired
  into CI. Target: empty baseline.
- **`proxy.Manager` mutex protects configuration fields too**
  (issue 080). The lock that already guarded the `routes` map
  was renamed from `routesMu` to `mu` and extended to cover
  the 8 fields `Configure` writes (`domain`, `tlsMode`,
  `bindHost`, `projectName`, `workspaceName`, `networkSubnet`,
  `containerIP`, `publish`). Today the path is single-shot at
  startup; the lock is preventive for the hot-reconfig flows
  (`raioz dev`, watch-mode reload) that ADR-028 already
  hardened for the routes map. New
  `TestConfigureConcurrentWithReaders` pins it under `-race`.
- **`UseCase.Execute` early phases extracted** (issue 079, step
  1 of an incremental decomposition). The project-dir
  resolution + legacy ADR-011 state sweep + project-env
  resolution moved to `usecase_prepare.go::resolveProjectContext`.
  `usecase.go` drops from 391 → 359 LoC, restoring headroom
  under the 400-line cap. Remaining phases (`runOrchestrationOrCompose`,
  `persistAndAnnounce`, `attachOrWatch` and the
  `processOrchestration` sub-phases) land in follow-ups.

### Documentation

- **Sibling mode A trust model written down** (ADR-040, issue
  076). ADR-008 introduced `project:` siblings without
  explicitly publishing the trust model, leaving reviewers
  unsure whether H1/H2/H3 ran against sibling yamls before
  spawn. ADR-040 records the answer ("transitive and
  unaudited, same threat model as ADR-036") and SECURITY.md
  gains a "Transitive trust via sibling projects" subsection
  recommending mode B when the developer does not fully
  trust the sibling. An opt-in `--audit-siblings` flag is
  scoped out for a future release.

### Added

- **`raioz down --force-state-cleanup`** (issue 071). Escape
  hatch for "Docker is dead and I just want my local state
  gone." When the project liveness probe fails with a known
  daemon-down signature (e.g. "Cannot connect to the Docker
  daemon", "connection refused on docker.sock"), the flag
  bypasses the probe and runs host-process teardown + state
  file removal. The success message names the
  `com.raioz.project` label so the user can `docker rm` the
  orphan containers when the daemon recovers. Without the
  flag, the same daemon-down detection now surfaces an
  actionable suggestion pointing at the flag.

### Fixed

- **Project lock evicts after 24h to survive PID wraparound**
  (issue 075). `internal/lock/lock.go` uses an `O_EXCL` + PID
  file (portable to Windows; not `flock`). A SIGKILL'd parent
  that left its PID number reusable could see the kernel
  reassign that PID to a non-raioz process, making
  `isProcessRunning` return `true` and pinning the lock until
  the user `rm`-ed `.raioz.lock` by hand. The acquire path now
  also evicts when the lock file is older than 24h, regardless
  of liveness. Documented in `docs/LOCKS.md` under "Failure
  mode — parent SIGKILL and stale project lock."
- **Configuration drift emits one audit event per service**
  (issue 085). The drift detection in `internal/app/upcase/state.go`
  used to log a `warn` line and stop there; the
  `audit.LogDriftDetected` helper was exported with no live
  call site, so the audit log was missing the historical "when
  did this project start diverging" signal. Now every drifted
  service produces one `drift_detected` audit event with the
  field-level summary, alongside the existing live warning.
- **Legacy state migration failures are now user-visible**
  (issue 073). `MigrateLegacyStateDirs` (ADR-022) used to send
  both success and failure notes to `logging.Debug`, hidden at
  the default log level. Now successes log at info; skipped /
  failed sources escalate to `output.PrintWarning` so the user
  knows their pre-upgrade audit log / workspace state did not
  move. On failure the legacy dir also gets a
  `.raioz-migration-failed` breadcrumb (timestamp + error) so
  the user inspecting `~/.raioz/` later finds an explicit note
  instead of silence.
- **`mkcert` invocations now run under the caller's context**
  (issue 082). `EnsureCerts` used `exec.Command` instead of
  `exec.CommandContext`, so a macOS keychain prompt that never
  got answered would hang the parent indefinitely — Ctrl+C
  killed the raioz process but not the orphan mkcert. Now the
  caller's context kills the child cleanly, consistent with
  ADR-026's signal-handling umbrella. Signature changed:
  `EnsureCerts(ctx, domain)` instead of `EnsureCerts(domain)`.
- **Sibling spawn (ADR-008 mode A) gets a timeout** (issue 072).
  `spawnSibling` used to call `cmd.Wait()` unbounded — a hung
  child raioz held the parent forever. Capped at
  `RAIOZ_SIBLING_TIMEOUT` (default `10m`). Listed in
  `host.KnownDurationEnvs()` so `raioz doctor` surfaces
  overrides and warns on malformed values (ADR-035). The
  deadline error names the sibling dir and the env var, so
  the user knows exactly where to look and what knob to turn.

### Removed

- **Dead `internal/app/dependency_assist.go`** (issue 078). The
  exported `HandleDependencyAssist` had a single caller —
  its own test. The live implementation lives in
  `internal/app/upcase/dependency_assist.go`. Removing the
  duplicate eliminates -556 LoC and the grep-confusion that
  came with it.
- **`internal/resilience/circuitbreaker.go`** and its 7 wrapping
  call sites (issue 078). The breaker opened after 5 failures
  but the retry layer above it capped at 3 attempts, so the
  threshold was unreachable in practice — the two protections
  never composed. Each call site collapses to a plain
  `RetryWithContext` invocation; the retry behavior is
  unchanged in user-visible terms.

## [0.7.0] - 2026-05-14

Trust-boundary release. Three lines closed: `raioz.yaml` no longer
accepts credentials or unsafe paths (ADR-036), private repos clone
without downgrading the public-only hardening (issue 067 fases 1-3),
and the Windows runtime CI gate (ADR-030) actually runs green so the
release pipeline can vouch for windows binaries again. No
user-facing breaking changes.

### Added

- **YAML hygiene gates** (ADR-036). Three pre-flight checks that
  trip at config load:
  - **Secret scanner** — rejects `raioz.yaml` containing a known
    credential pattern (GitHub PATs `ghp_*`/`gho_*`/`ghu_*`/
    `ghs_*`/`ghr_*`, GitLab PATs `glpat-*`, AWS access keys
    `AKIA*`, Slack tokens `xox[bopa]-*`, PEM private keys).
    Error message never echoes the leaked literal — a committed
    secret is a credential-rotation incident, the scanner stops
    it at the boundary.
  - **Path traversal rejection** — every path declared in
    `raioz.yaml` must resolve inside the project dir (sibling
    project paths excepted) and may not target system locations
    like `/etc` or `/root`. Catches typos and traversal before
    they reach disk.
  - **Unpinned image warning** — `dependencies.<n>.image:` with no
    tag or `:latest` emits a warning at load. Digest-pinning
    (`@sha256:…`) is accepted; compose-backed deps without
    `image:` are unaffected.
- **`services.<n>.auth` selector** (issue 067, fases 1-3
  complete). Picks the auth strategy `raioz clone` / `raioz dev`
  apply when reaching a private repo:
  - `auth: inherit` — fully delegates to the developer's git
    config (helper, ssh-agent, Kerberos, OS keychain).
  - `auth: strict` (default, empty) — preserves v0.1 public-only
    hardening bit-for-bit. No credential.helper, no
    GIT_ASKPASS, no GIT_SSH_COMMAND, no terminal prompts.
  - `auth: gh` — scopes `gh auth git-credential` to the single
    git invocation. Token resolution lives inside the gh
    process; nothing on the command line, no global config
    mutation. Validate fails fast when `gh` is missing or
    `gh auth login` hasn't completed.
  - `auth: ssh` — rewrites `https://{github,gitlab,bitbucket}`
    URLs to `git@host:owner/repo.git` and runs git over SSH with
    `StrictHostKeyChecking=accept-new BatchMode=yes
    ConnectTimeout=10`. Trust ssh-agent / `~/.ssh/config` for
    identity selection. Self-hosted hosts pass URLs through
    unchanged.
  - Validation rejects unknown values; declaring `auth:` without
    `git:` warns instead of dropping silently.
- New `internal/git/auth/` package — `Provider` abstraction that
  gives every clone site (`ForceReclone`, `EnsureReadonlyRepo`,
  `EnsureEditableRepo`) one seam to swap hardening for per-service
  auth strategies.

### Changed

- `HostRunner.Stop` on Windows now sends a real graceful signal.
  `KillProcessTree` switched from `taskkill /T` (WM_CLOSE — silent
  no-op for console apps) to `GenerateConsoleCtrlEvent(CTRL_BREAK_EVENT)`,
  the Windows analogue of SIGTERM for console processes.
  `SetNewProcessGroup` now wires `CREATE_NEW_PROCESS_GROUP` so the
  signal is deliverable. Stops cutting to the 5s timeout +
  ForceKill loop on every host-service teardown.
- Centralized the clone-hardening helper inside `internal/git/` so
  the three call sites that copy-pasted the
  `credential.helper=`/`GIT_ASKPASS=echo`/`GIT_SSH_COMMAND=false`/
  `GIT_TERMINAL_PROMPT=0` setup verbatim share one source of truth.
- Build-tagged helpers replace skips on Windows runtime CI
  (issue 068): `ports_probe_{unix,windows}.go` map
  `WSAECONNREFUSED` / `WSAEADDRINUSE` so the TCP probes return
  definitive answers; `rename_{unix,windows}.go` wraps
  `os.Rename` with a retry-backoff loop on
  `ERROR_SHARING_VIOLATION` / `ERROR_ACCESS_DENIED` (antivirus /
  indexer / concurrent reader); `dir_unwritable_{unix,windows}_test.go`
  uses `chmod 0555` on Unix and `icacls /deny <USER>:(W)` on
  Windows to set up the same precondition cross-platform.

### Fixed

- 13 OS-specific tests that the Windows CI gate (ADR-030) surfaced
  on the v0.6.0 push now run green on `windows-latest`. Causes
  covered: path-separator assertions (`filepath.ToSlash`),
  `HOME` vs `USERPROFILE` for `os.UserHomeDir`-driven helpers
  (`setHome` helper in cert tests), legacy-migration setup
  (`USERPROFILE` alongside `HOME`), the file-permission assertion
  in `TestSaveAndLoadProcessesState` (now conditional — Windows
  ACL doesn't map to POSIX mode bits), `TestKillProcessTree_RealChild`
  (cross-platform binary choice + CTRL_BREAK_EVENT delivery),
  `TestSaveProjectRoutes_AtomicUnderConcurrency` (rename retry
  loop), `TestAssertProxyDirWritable_DirReadOnly` (icacls deny
  ACE setup). Issue 068 closed at 100%.
- `renameWithRetry` returned `os.Rename`'s error bare; wrapcheck
  flagged it. Wrapped with `fmt.Errorf("rename %s → %s: %w", ...)`
  on both Unix and Windows variants.
- `scripts/check-config-fixtures.sh` no longer fires on
  comment-only edits to schema files (`yaml_types.go` /
  `yaml_aux_types.go`). Now diffs each file and only counts as
  a "real schema change" when at least one non-comment,
  non-blank line moved.

### Notes

- The Windows port keeps existing pre-v0.6.0 skips in
  `internal/infra/exec/` and `internal/host/process_test.go`
  (tests that genuinely require a Unix shell). Those are out of
  scope for issue 068 — a separate sweep.
- ADR-037 (replaceable edge router) was authored during this
  cycle but lands in v0.8 — not implemented yet. See
  `docs/decisions/037-replaceable-edge-router.md` for the
  scoped V1 plan.

## [0.6.0] - 2026-05-14

Minor release. Tightens the proxy port contract, lands meta-orchestrator
opt-in profiles, and closes several quality gaps flagged by the audit
sweep (issues 048-064). One BREAKING change in the internal
`ProxyManager` port; user-facing YAML stays backward compatible.

### Added

- **Meta-orchestrator profiles** (issue 048). `kind: meta` configs gain
  a `profiles:` field per sub-project. Empty list = always-on;
  non-empty = skipped unless the user passes `--meta-profile <name>`
  matching one. `raioz down` deliberately ignores profiles so a sub
  started under a different set can't strand. Distinct from the
  service-level `--profile` flag (no namespace collision).
- **Lifecycle audit events** (ADR-026 / issue 048). `up`/`down`/`restart`
  emit start+complete pairs with a propagated `correlation_id` so
  recursive sibling spawns share IDs across audit logs. `dev`
  promote/revert and sibling-deferred verdicts also emit events.
- **`version:` schema gate** (ADR-031 / issue 054). Missing, newer,
  older, or malformed `version:` values now emit distinct warnings
  instead of silent acceptance. Escalation plan published: v0.7
  hard-errors past-version, v1.0 hard-errors any mismatch.
- **i18n source-discipline lint** (ADR-027 / issue 058). New
  `make check-i18n-source` enforces a shrinking baseline so new
  `output.Print*` calls must route through `i18n.T(...)`.
- **App-layer infra-imports ratchet** (ADR-029 / issue 049). Baseline
  list of files allowed to import `internal/{docker,proxy,orchestrate}`
  directly; new files fail outright. Wired into `make check`.
- **Windows runtime CI** (ADR-030 / issue 050). New
  `Unit tests (Windows)` job runs on push to develop/main against
  OS-sensitive packages. PRs keep the cheaper cross-compile gate.
- **Goreleaser dry-run on every PR** (ADR-033 / issue 056). Catches
  packaging-time regressions (archive templates, changelog regex,
  `verify-stamp.sh` script) before tag.
- **`raioz doctor::checkEnvironment`** (ADR-035 / issue 062). Surfaces
  resolved duration env vars and flags typos like
  `RAIOZ_LAUNCHER_TIMEOUT=60` (missing unit) loudly.
- Documentation: `docs/SECURITY.md`, `docs/STATE.md`, `docs/LOCKS.md`,
  unified env-var reference in `CONFIG_REFERENCE.md` (issues
  051 / 052 / 053 / 063).

### Changed

- **BREAKING (internal)** `ProxyManager` port keeps only
  `Configure(cfg ProxyConfig)` (ADR-013 Phase 2 / ADR-032 /
  issue 055). The eight per-field setters (`SetDomain`, `SetTLSMode`,
  …) are gone. `ProxyConfig.TLSMode` is the typed
  `interfaces.TLSMode` enum (`TLSModeLocal` / `TLSModeACME` /
  `TLSModeManual`), not a string. User YAML still accepts the legacy
  aliases `mkcert` / `letsencrypt` through `ParseTLSMode`.
- Malformed duration env vars now warn once per (process, var) via
  `sync.Map` dedup (ADR-035 / issue 062).
- Shared-map mutexes for `proxy.Manager.routes` and
  `orchestrate.HostRunner.{processes,launchers}` (ADR-028 /
  issue 059).
- Removed transient `issue NNN` references from source comments;
  durable ADR cites stay. Trimmed verbose follow-up/TODO-style intent
  notes (issue 064 + comment audit).

### Fixed

- `HostRunner.Start` now closes the parent's log fd in the wait
  goroutine so long watch-mode sessions stop accumulating handles
  until GC (ADR-034 / issue 061). Linux regression test polls
  `/proc/self/fd`.
- Sibling spawns reap on parent exit via signal context +
  `Pdeathsig = SIGTERM` (ADR-026 / issue 057). macOS/Windows fall
  back to ctx cancel.
- `install.sh` no longer drops into dev mode when piped via stdin
  and cleans its tempdir via a global EXIT trap.
- Coverage for the destructive `down --conflicting` /
  `--all-projects` / `sweepLauncherOrphans` / `downSelectiveServices`
  paths went from 0% to 80-100% (issue 060). Package coverage
  71.3% → 73.8%.

### Notes

- `--meta-profile` and the service-level `--profile` flag are
  separate namespaces and can be combined in the same command.
- The corpus test now routes `kind: meta` fixtures through
  `LoadMetaConfig` so the meta shape is part of the locked contract.
- Internal cleanup: dead `readLogTail` wrapper deleted, orphan
  comments stripped (issue 064).

## [0.5.2] - 2026-05-14

Patch release. Closes the version-stamping gap that left every
official binary from `v0.4.0` onwards reporting `version dev`,
and reworks `install.sh` so the freshly installed binary actually
wins `command -v raioz`.

### Fixed
- Release binaries now report their real version. `.goreleaser.yml`
  injected ldflags into `main.{version,commit,date}`, but the
  variables live in `raioz/internal/cli.{Version,Commit,BuildDate}`
  — every official tarball from v0.4.0 onwards reported
  `version dev`. Fixed by aligning the ldflag paths with the
  Makefile, and adding a smoke-test step in `release.yml` that
  fails the workflow if the produced binary is unstamped.
- `internal/cli/version.go` now falls back to
  `runtime/debug.ReadBuildInfo()` when ldflags didn't inject
  metadata. This makes `go install github.com/ingeniomaps/raioz/cmd/raioz@vX.Y.Z`
  produce a correctly-versioned binary, and defends against future
  ldflag regressions.

### Changed
- `install.sh` is now PATH-aware. The default install directory is
  the first of `~/.local/bin`, `~/bin`, `/usr/local/bin` that is
  already on the user's PATH — so the freshly installed binary
  isn't silently shadowed by an older copy in a higher-priority
  directory. Override with `INSTALL_DIR=...` as before. The
  post-install step now also detects when `command -v raioz`
  resolves to a different copy than the one we just wrote, and
  prints concrete cleanup instructions instead of claiming success.

## [0.5.1] - 2026-05-14

Build-fix release. `v0.5.0` tagged successfully but the goreleaser
build failed at the Windows targets — `internal/proxy/workspace_lock.go`
(ADR-010, shipped in `v0.5.0`) used `syscall.Flock` / `syscall.LOCK_EX`
which only exist on Unix. Linux CI never caught it because it only
cross-builds against itself. No published artifacts were affected;
this release replaces the missing `v0.5.0` binaries.

### Fixed

- **Windows cross-compile.** Split `internal/proxy/workspace_lock.go`
  into a platform-neutral shell plus `workspace_lock_unix.go`
  (`syscall.Flock`) and `workspace_lock_windows.go`
  (`golang.org/x/sys/windows.LockFileEx` — already a transitive
  dep, no new imports). Both implementations honor the ADR-010
  contract: exclusive advisory lock, blocking acquire, idempotent
  release.

### Changed

- **CI cross-compile gate.** `ci.yml`'s test job now runs
  `GOOS=windows GOARCH=amd64 go build ./cmd/raioz` and the matching
  `GOOS=darwin` build after the linux build. Adds ~15s to the test
  job and would have failed the v0.5.0 commit instead of the
  release.

## [0.5.0] - 2026-05-14

The headline is **architecture hardening**: the legacy `.state.json`
snapshot API is gone (ADR-011 phases 1-3), domain model types own
themselves (ADR-009), runner dispatch goes through a package-init
registry instead of a 23-case switch (ADR-019), and snapshot / tunnel
/ proxy lifecycles route through use-case ports (ADR-014/015/016)
behind matching adapters under `internal/infra/`. Eight ADRs that
used to live as prose in `CLAUDE.md` are now standalone documents.
Plus a `preUp:` hook for bootstrap that needs sibling-spawned deps,
a unified `naming.RaiozStateDir()` with XDG-conformant resolution,
audit-log rotation, and a launcher-pattern container wait so
`raioz up` no longer claims "ready" while `docker compose up
-d --build` is still building.

### Added

- **`preUp:` hook** (ADR-024) — runs after infra and sibling-spawn but
  before the project's own services. Use it for bootstrap that needs
  a workspace dep already reachable (`make createdb` against a
  sibling-spawned postgres). `pre:` keeps its pre-everything contract.
  Failure aborts. YAML-mode only. The hook runs on the host — reach
  deps via published `localhost:port`, not container DNS.
- **`naming.RaiozStateDir()`** as the single source of truth for
  runtime state (ADR-022). Resolution: `RAIOZ_HOME` →
  `$XDG_STATE_HOME/raioz` → `~/.local/state/raioz`. `audit`, `ignore`,
  and `workspace` all delegate; `MigrateLegacyStateDirs` runs once
  from `rootCmd.PersistentPreRun` to lift `~/.raioz` and
  `/opt/raioz-proyecto` into the unified root on upgrade.
- **Audit-log rotation** (ADR-020). `internal/audit/audit.Log`
  rotates `audit.log` to `audit.log.1` once it crosses a 10 MiB soft
  cap. Rotation failures don't drop events.
- **Dev-build warning** (ADR-021). A binary built without `-ldflags`
  (plain `go build`, `go install`) prints a one-time stderr warning
  at startup pointing at `make build` / the right ldflags;
  `raioz doctor` surfaces the same signal as a yellow `Build info`
  check. `CONTRIBUTING.md` documents the reproducible build invocation.
- **`raioz yaml lint`** subcommand. Reports each field your
  `raioz.yaml` uses alongside the version that introduced it, and
  warns when `version:` is missing. Powered by `since: vX.Y.Z`
  markers on every yaml-tagged field plus an AST walker.
- **Optional `version:` field** at the top of `raioz.yaml`. Loading
  emits a warning when absent; `raioz init` and `raioz migrate yaml`
  write `version: "1"` on new files. Locks the schema for future
  binaries.
- **Workspace-scoped proxy reload lock** (ADR-010). A second
  `raioz up` in the same workspace could render a different Caddyfile
  and reload Caddy in arbitrary order. A flock now serializes
  `SaveProjectRoutes`, `RemoveProjectRoutes`, and `Reload` within
  and across processes.
- **`ResolveContainer`** in `internal/naming` probes the canonical
  name then falls back to `com.raioz.*` labels, closing the gap
  where compose deps with a custom `container_name:` made the proxy
  and discovery point at the wrong container.
- **Sibling re-probe before dispatch.** A `raioz down` of a sibling
  between `decideSibling` and the consumer's dispatch left env vars
  wired at containers that no longer existed. The re-probe now
  fails fast with `SIBLING_DOWN` and a `cd <sibling> && raioz up`
  hint.
- **Eight new ADRs** under `docs/decisions/` covering wiring, the
  CLI thin-viz exception, runner registry, audit rotation, dev-build
  warning, unified state paths, state-mirrors-reality, the `preUp:`
  hook, and the launcher-pattern container wait. Old prose in
  `CLAUDE.md` collapsed to an index.
- **`docs/OBSERVABILITY.md`** — when to use `logging` vs `audit` vs
  `notify` vs `output`, the event matrix, and a worked example of
  how `raioz up` materializes across all four. Linked from
  `ARCHITECTURE.md`, `CLAUDE.md`, and `CONTRIBUTING.md`.
- `raioz switch` — closes the remaining gap from #24 (camino B).
  Detects active raioz projects (cross-workspace) holding host
  ports declared in the cwd's `raioz.yaml`, prompts with the list
  of offenders + the ports they hold, stops them on confirmation,
  then runs `raioz up`. `--yes` skips the prompt for scripting;
  `--keep proj1,proj2` spares specific projects from teardown.
  Detection shares `docker.ValidatePorts` with `down --conflicting`
  and `ports --conflicting` so the three commands stay aligned.

### Changed

- **Domain model types own themselves** (ADR-009). `Deps`, `Service`,
  `Infra`, `ProjectState`, and the state graph moved to
  `internal/domain/models`; every caller now uses `models.X`.
  `go list -deps raioz/internal/domain/...` no longer shows
  `config`, `state`, `detect`, or `infra` — the inversion holds.
- **`DockerRunner` segregated into six interfaces** (ADR-012 Plan B).
  Six narrow ports (`ContainerManager`, `ComposeRunner`,
  `NetworkManager`, `VolumeManager`, `ImageValidator`,
  `PortValidator`) replace the 46-method aggregate. The aggregate
  keeps embedding all six so existing callers compile unchanged,
  but new tests can mock only the surface they exercise.
- **Snapshot / tunnel / proxy lifecycles** now route through
  use-case ports (ADR-014/015/016): `interfaces.SnapshotManager` +
  `internal/app/snapshotcase`, `interfaces.TunnelManager` +
  `internal/app/tunnelcase`, and `internal/app/proxycase` with
  `Status` / `Stop` use cases plus a preflight composable from
  three probes (mkcert + ports 80/443 gated on `publish:`).
  Adapters under `internal/infra/{snapshot,tunnel,proxy}` wrap the
  concrete packages.
- **Proxy configuration via a single value** (ADR-013 Phase 1).
  `interfaces.ProxyConfig` + `ProxyManager.Configure` replace the
  4-8 setter dance with a struct literal. Eight per-field setters
  marked `Deprecated`; the migration is opportunistic.
- **Adapter wiring moved to `internal/cli/wiring.go`** (ADR-018).
  `internal/app/dependencies.go` now owns only the struct shape and
  `NewDependenciesWithMocks`; production wiring lives next to the
  CLI. Two new thin adapters (`internal/infra/proxy` and
  `internal/infra/discovery`) bring every adapter under
  `internal/infra/`. `wiring_test.go` guards every port is wired.
- **Runner dispatch via package-init registry** (ADR-019). Replaces
  the 23-case switch in `Dispatcher.selectRunner` with a `runtime →
  selector` map populated by each runner file's `init()`.
  `models.AllRuntimes()` returns the canonical list;
  `TestAllRuntimesHaveRunner` enforces exhaustiveness — a new
  `Runtime` constant added without a `register()` call now fails CI
  instead of silently hitting "unsupported runtime" at first dispatch.
- **CLI thin-viz exception codified with a lint gate** (ADR-017).
  Every `internal/cli/*.go` must import `raioz/internal/app` unless
  it appears on the exempt list (scaffolding, parent commands,
  pure-viz commands, plus one tagged tech-debt). The list lives in
  three coordinated places — the lint script, `ARCHITECTURE.md`,
  the ADR — so silent expansions surface in review.
  `make check-cli-layering` wires the gate into `make check`.
- **Naming label filters** (`internal/naming/labels.go`) replace
  three container-filter sites that built the `com.raioz.*` label
  map by string literal. A rename of any key would have silently
  bypassed them; `make check-labels` now prevents the regression.
- **Schema fixture corpus** under `internal/config/testdata/configs/`
  isolates 18 documented `raioz.yaml` combinations.
  `TestConfigCorpus` parses every fixture through `LoadYAML`;
  `check-config-fixtures.sh` fails CI when `yaml_types.go` changes
  without a matching fixture diff.
- **Toolchain minimum raised to Go 1.26.** CI workflows (`ci.yml`,
  `release.yml`) and `go.mod` now require 1.26; 1.24 fell out of
  the Go team's support window. `golangci-lint` pinned to
  **v2.12.2** (built with Go 1.26.2); v2.1.6 refused to lint a
  Go 1.26 project.
- `golang.org/x/sys` bumped 0.38.0 → 0.44.0 — includes a windows
  `uint16` overflow fix in `NewNTUnicodeString` that directly
  affects raioz's proctree code path.

### Fixed

- **Launcher-pattern premature ready** (ADR-025). When a host
  `command:` exits cleanly inside the settle window and the user
  declared `proxy.target:` with a container name, HostRunner now
  polls Docker for that container after the launcher exits (up to
  `RAIOZ_LAUNCHER_TIMEOUT`, default 60s) before reporting ready.
  `raioz down` drains in-progress builds before invoking `stop:`
  (`RAIOZ_LAUNCHER_DRAIN_TIMEOUT`, default 30s) so no orphan
  containers when the build finishes post-stop. Host-shaped targets
  (`host.docker.internal`, IPs, dotted names) skip the wait.
- **Custom `stop:` env inheritance + visible failures.** `cmd.Env`
  ran as nil-or-RAIOZ_ENV_FILE-only, so the child had no `PATH` and
  `make dev-docker-stop` / `docker compose down` wrappers failed
  silently while raioz printed "Project stopped" and left containers
  running. Seed `cmd.Env` from `os.Environ()` before overrides,
  collect per-service failures, render an `[error]` block, and
  return `ErrCodeServiceStopFailed` so `raioz down` exits non-zero
  when a service couldn't be stopped.
- **`raioz.root.json` cleanup on `down`** (ADR-023). `up` wrote a
  per-project snapshot drift detection reads on the next `up`;
  `down` never deleted it, so a project that hasn't run in months
  still surfaced as "drift" against current config. `root.Delete(ws)`
  is now invoked from `downOrchestrated` when no raioz-labeled
  containers survive the teardown. Selective downs (`raioz down svc`)
  leave the file alone.
- **Atomic proxy route persistence** (cef0fa2). Two `raioz up` in
  the same workspace could race on each other's route files: the
  Caddyfile reader would observe a partial write and silently drop
  that project. Writes now use temp + rename, parse failures log
  instead of silencing.
- gosec G702 (command injection via taint) and G703 (path traversal
  via taint) now excluded by design — same class as G204 + G306,
  raioz orchestrates other binaries and reads user-configurable
  paths as its contract.
- **`staticcheck` / `govet` quickfixes** (3106126). 25
  `staticcheck QF1012` (`WriteString` of `fmt.Sprintf` collapsed to
  `fmt.Fprintf`) and one `govet inline` (`reflect.Ptr` →
  `reflect.Pointer`), surfaced by the v2.12.2 bump.

### Removed

- **Legacy `.state.json` snapshot API** (ADR-011 phases 1-3).
  `state.{Save,Load,Exists}` and the matching `StateManager`
  methods plus `CompareDeps` / `FormatChanges` are gone, along with
  the infra adapter wrappers. The workspace-project conflict prompt
  in `upcase/dependency_assist.go` retired with them — without the
  snapshot there is no way to materialize the previous project's
  config for a diff, and reconstructing from labels alone yields an
  unactionable merge prompt. `raioz down --conflicting` covers the
  multi-project workspace collision case via labels.
- `CheckAlignment` now keeps only the branch-drift path; the
  config-vs-state comparison disappeared with the snapshot.
- `scripts/lint-state-legacy.sh` and its make target — there's
  nothing left to guard.

## [0.4.0] - 2026-05-12

The headline is multi-project orchestration: a raioz project can now
declare another raioz project as a dependency (#26), and a top-level
`kind: meta` config delegates up/down/status to a list of sub-projects.
The on-ramp for both: `raioz up` now detaches by default, so siblings
and sub-projects can be brought up in parallel without fighting for
the workspace lock. Plus a round of selective-command UX (`raioz
down`/`restart`/`status` accept names), the lint baseline migrated
from golangci-lint v1 → v2, and a batch of fixes around proxy / status
/ host-launcher edge cases that surfaced in the keycloak and storefront
pilots.

### Added

- Sibling raioz projects as dependencies (#26). A `dependencies.<n>`
  entry can now point at another raioz project in the same workspace
  via `project: ../sibling` (mode A: the sibling *is* the dep, raioz
  brings it up recursively when needed) or `siblingProject: ../sibling`
  combined with `image:` (mode B: fallback to the local image when the
  sibling isn't running). `requiredHostname:` validates that the
  sibling's raioz.yaml actually declares the hostname this consumer
  expects. `raioz down` of the consumer never tumba al hermano — the
  sibling has its own lifecycle, and mode B skips are persisted in
  `.raioz.state.json` so down doesn't try to tear down a container
  that was never created. Cycles (A → B → A) fail fast with the chain
  printed via `RAIOZ_SIBLING_STACK`.
- `kind: meta` at the top of `raioz.yaml` turns the file into a
  meta-orchestrator: `projects: [path, …]` lists sub-projects that
  `raioz up`/`down`/`status` walk in order (down in reverse). Each
  sub runs in its own `raioz` process (`os.Args[0]`) so global state
  stays isolated. Optional subs survive failures; non-optional aborts
  abort the whole up. Lets a single `raioz up` bring up an entire
  multi-repo workspace from one cwd.
- Selective targeting on three commands:
  - `raioz down [name…]` stops only the named services/deps, leaving
    network + proxy + state intact. Unknown names fail loudly with
    the list of valid targets — no more silently tearing down the
    whole project when the user thought they were stopping one
    service.
  - `raioz status [name…]` filters the report to the named entries.
    Unknown names error so typos don't silently widen the report.
  - `raioz restart [name…]` in YAML mode now correctly handles
    `--all` and `--include-infra`, gathers services and infra in
    deterministic order, and restarts host services (with `command:`)
    through the same path `up` uses.
- `raioz ports --conflicting` — read-only report of host ports
  currently held by other raioz projects or unrelated processes,
  with the resolution actions the interactive allocator would have
  offered. No state changes; useful in CI / dry-run contexts.
- Host launcher safety nets:
  - `command:` launchers that exit 0 (foreground process detaches
    docker / spawns a container) get a structured warning when no
    `stop:` is declared — without `stop:`, the next `raioz down`
    has nothing to call.
  - Immediate post-start death now detected: if the host process
    exits within a settle window after launch, `raioz up` reports
    the failure instead of silently claiming the service is up.
- Status: when the canonical container name misses (compose runtime
  picks its own naming, user-supplied `name:` override, etc.), status
  now falls back to `com.raioz.project` + `com.raioz.service` labels.
  `IdentifyPortOccupant` prefers labels over the prefix heuristic so
  preflight stops false-flagging the user's own deps as conflicts.
- Status priority for host services with launcher commands: when the
  service declares `proxy.target:`, that container becomes the source
  of truth — the PID-alive heuristic loses, because the user already
  named the contract.

### Changed

- **`raioz up` now detaches by default.** `--attach` keeps the old
  foreground/stream-logs behavior; `--watch` keeps following files for
  hot-reload. The workspace lock is released as soon as bring-up
  completes instead of being held for the whole foreground session.
  This unblocks running two projects from the same workspace in
  parallel and is a prerequisite for the sibling-spawn flow (#26) and
  `kind: meta` (above). **Breaking** if a script assumed `raioz up`
  blocked until Ctrl+C — add `--attach` to preserve that behavior.
- Lint baseline migrated to golangci-lint **v2** schema. CI bumped to
  `golangci-lint-action@v8`. Functional ruleset (errcheck, gosec,
  revive, wrapcheck, govet, staticcheck, …) unchanged from v0.2.0.
- Network creation is now label-stamped (`com.raioz.managed=true`)
  and `raioz down` sweeps by label rather than by name prefix. Stops
  leaking networks named by compose-managed sub-projects that don't
  match the `raioz-` prefix.

### Fixed

- Compose-runtime services now resolve under the proxy (#43). The
  network overlay publishes `{prefix}-{project}-{service}` as a
  network alias on the workspace network. Without it, the Caddyfile's
  `reverse_proxy <canonical>` line hit NXDOMAIN — every compose-
  backed service returned 502 with no log signal — because docker
  compose names containers `{compose-project}-{service}-{num}`.
- Dependencies declared with `compose:` (no `image:`) no longer
  surface as `:latest` in `raioz status` or trigger a
  `docker pull :latest` (invalid reference format) in error
  suggestions when start fails (#44). `extractTag("")` now returns
  `""` instead of inventing `"latest"`, and `DependencyStartFailed`
  branches on image presence with a compose-oriented suggestion when
  the dep is compose-backed.
- `raioz restart --all` and `raioz restart --all --include-infra` in
  YAML mode now actually iterate the services / infra instead of
  printing "No services specified. Use service names or --all" —
  suggesting the very flag the caller had already passed (#45).
- `Starting infrastructure (N)` no longer counts deps deferred to
  sibling raioz projects (#26 polish). The number now reflects only
  the deps that will actually be dispatched.
- Workspace state moved out of `/tmp` to `$XDG_STATE_HOME`
  (default `~/.local/state/raioz/…`). Previously, `/tmp` getting
  cleared by the OS could leave the Caddy container with a
  bind-mount source that no longer existed, blocking every
  subsequent `raioz up` with a cryptic "is a directory" error
  (issue 015 → GitHub #42). Legacy `/tmp` paths are cleaned by the
  next `down`.
- `raioz up <name>` (selective bring-up) no longer wipes all
  `HostPIDs` from local state — only PIDs for services actually in
  scope are reconciled, so untouched host services keep running
  across selective ups.
- Last project leaving the workspace properly removes the per-project
  Caddyfile and routes directory; previously, residue accumulated
  in `~/.local/state/raioz/…/proxy/routes/`.
- Host launcher cleanup: if process-group kill doesn't reap children
  (some launchers double-fork to detach), raioz now falls back to a
  PID-by-PID kill and a final cwd-scoped sweep before declaring the
  service stopped. Eliminates orphan processes left behind by
  `make dev-docker`-style launchers.
- Sibling-deps polish (all carry `(#26)` in the commit log):
  preflight accepts deps with only `project:` (no image/compose);
  recursive sibling spawn skips the workspace lock (was deadlocking
  on parent-still-holding); cycle detection now logs the full chain
  instead of `A → A`; selective `raioz down <sibling-dep>` is no
  longer a silent no-op; port allocator skips mode A sibling deps
  (the sibling allocates its own ports); sibling deps are excluded
  from health checks, proxy routing, and endpoint reporting because
  the consumer doesn't own those containers.

### Migration

If you had a script doing `raioz up && do_thing_after_services_are_up`
counting on `raioz up` to block, add `--attach`:

```diff
- raioz up
+ raioz up --attach
```

Or, the idiomatic replacement: drop the `--attach` and let `up`
return immediately — `raioz status` / `raioz logs` cover the
follow-up needs that foreground mode was filling.

## [0.3.0] - 2026-04-17

Follow-ups to v0.2.0 surfaced by pilot users running
workspace-shared mode: a proxy-field plumbing gap exposed in
runtime, a second class of silent-field-drop in the
workspace-merge clone path, and a new multi-hostname surface for
admin/user split patterns (Keycloak, gradual domain migrations).
No breaking changes to `raioz.yaml` or CLI flags.

### Added

- `services.<n>.hostnameAliases` and `dependencies.<n>.hostnameAliases`
  — expose the same upstream under extra subdomains without duplicating
  the declaration. Aliases share one Caddy site block (single
  `reverse_proxy`, one TLS directive under mkcert) and each one gets its
  own `--network-alias` so container→container DNS works for every name.
  Unblocks the Keycloak admin/user split (`sso.example.dev` +
  `accounts.example.dev`) and any multi-hostname API pattern. Empty list
  = prior behavior.
- `raioz down --conflicting` and `--all-projects`. The first stops
  sibling projects (cross-workspace) whose published host ports collide
  with the cwd's `raioz.yaml`, freeing the ports so `raioz up` can
  proceed without a manual `cd` to the other repo. The second stops
  every active raioz project except the cwd's. Detection uses the
  `com.raioz.project` container label; teardown uses `docker rm -f`
  per label. Bypasses the other project's `post:` hook and leaves its
  `.raioz.state.json` stale — the next `raioz up` in that repo
  reconciles via state-vs-docker diff. Flags are mutually exclusive
  and never touch the cwd project itself.

### Fixed

- `dependencies.<n>.hostname:` and `dependencies.<n>.proxy.port:` are
  now honored by the proxy. Both fields parsed cleanly but were dropped
  by the YAML→`Infra` bridge before reaching `buildProxyRoute`, so
  deps fell back to the entry name as the subdomain and to the
  detection-picked port as the upstream. Multi-port images (e.g.
  `mailhog/mailhog` exposing 1025 SMTP + 8025 UI) ended up routed to
  the wrong port. Added `Hostname` to `Infra`, propagated both fields
  through `yaml_bridge`, and made `proxy.port` standalone (no
  `proxy.target`) override the detected port. Also stops emitting the
  `legacy ports:` warning when a dep declares `proxy:` or `hostname:`
  — the recommended migration to `publish:` + `expose:` would break
  routing in those cases.
- `dependencies.<n>.hostname:` is now honored in runtime under
  workspace-shared mode. The YAML bridge already populated
  `Infra.Hostname` (the fix above), but `cloneInfraEntry` in the
  workspace-merge path dropped it on every re-up, so the persisted
  route and Caddyfile kept falling back to the entry name. Root cause
  was the same class of silent-field-drop previously fixed for
  `ProxyOverride`: the clone functions reinstantiated the struct field
  by field and new fields weren't listed. `cloneInfraEntry` now copies
  `Hostname`, `HostnameAliases`, and `Seed` (latent bug — the seed file
  list for `/docker-entrypoint-initdb.d/` was also being dropped).
  Regression guarded by a generative test that reflects over every
  exported field on `config.Service` and `config.Infra` and fails if
  the clone returns a zero value — next time someone adds a field, CI
  rejects with a pointer to the clone function to update.

## [0.2.0] - 2026-04-15

Pays back the technical-debt items the v0.1.0 release deferred:
linters, Windows binaries, dependency tracking, image-port detection,
and a coverage push. No breaking changes to `raioz.yaml` or CLI flags.

### Added

- Windows binaries (`windows/amd64`, `windows/arm64`) ship from
  goreleaser. Process-tree management (Setpgid + group kill on Unix)
  and disk-space probes (`syscall.Statfs`) split behind `_unix.go` /
  `_windows.go` build tags. New `internal/host` exports
  `KillProcessTree`, `ForceKillProcessTree`, `SetNewProcessGroup`, and
  `IsProcessAlive` so the three sites that needed Unix-only signals
  (host runner, host lifecycle, down) share a single cross-platform
  abstraction. Windows uses `taskkill /T` for tree kill, `tasklist`
  for liveness, and `golang.org/x/sys/windows.GetDiskFreeSpaceEx` for
  disk space.
- Proxy routes for image-based dependencies now read `EXPOSE` from the
  image manifest. After deps start, raioz runs
  `docker image inspect --format '{{json .Config.ExposedPorts}}'` for
  any dep whose `detection.Port` is still 0, picks the lowest TCP
  port, and writes it back so the proxy reaches `postgres:5432`,
  `pgadmin4:80`, etc. without the user copying the port into `ports:`
  or `expose:`. Results cache per `image:tag` for the process
  lifetime; lookup failure preserves the existing `Port: 0` fallback
  chain.
- Dependabot now tracks GitHub Actions versions
  (`actions/checkout`, `setup-go`, `golangci-lint-action`, etc.)
  alongside Go modules. Weekly Monday schedule, separate commit
  prefix (`ci`), 5-PR cap.

### Changed

- Lint baseline tightened in four atomic PRs:
  - `errcheck` enabled; `_test.go` excluded. 37 production sites
    addressed (best-effort cleanup gets explicit discards with
    why-comments; real errors propagate or log; Cobra flag boilerplate
    discards).
  - `gosec` enabled; G204 (subprocess with variable) and G306
    (WriteFile permissions) excluded globally with rationale — raioz
    orchestrates docker by design and writes user-readable configs.
    G115 suppressed inline at the one safe site (filesystem block
    size cast).
  - `revive` enabled with a curated 17-rule set (default fires
    ~980 issues mostly from `unused-parameter` and `exported`, which
    don't fit this codebase's conventions). Fixed 5 production hits:
    `copy`/`max` builtin shadowing, empty blocks, var-declaration
    redundancy, if-return collapses.
  - `wrapcheck` enabled scoped to errors from outside raioz
    (`ignorePackageGlobs: raioz/internal/**`); `internal/infra/`
    (hexagonal adapter layer) and `_test.go` exempted. 58 stdlib /
    third-party error sites wrapped with `fmt.Errorf("…: %w", err)`.
- Coverage threshold raised from 70% to 73%, with `internal/mocks`
  and `internal/testing` excluded from the metric (test
  infrastructure, not production code). Real total now ~74%. New
  unit tests cover pure helpers in `compose_spec`, `hosts`,
  `update_port`, `infer_deps`, `naming`, `host/proctree`,
  `production`, and `output`. Path to 80% needs integration tests
  under a live Docker daemon — see ROADMAP.

### Fixed

- `host_runner.Restart` no longer ignores the error from `Stop`
  ahead of `Start` — silenced explicitly with a comment so the next
  reader knows the intent.
- `cleanStaleHostProcesses` no longer silently drops the
  `state.SaveLocalState` error after clearing PIDs — the call is
  best-effort but documented.

## [0.1.1] - 2026-04-15

Patch-level fixes for configuration parsing, surfaced by the keycloak
pilot user configuring `raioz.yaml` against v0.1.0 (2026-04-14).

### Added

- `dependencies.<n>.proxy: {target, port}` — mirror of the existing
  `services.<n>.proxy:` escape hatch. Overrides proxy detection for a
  dependency whose runtime raioz can't fully introspect (e.g. a
  `compose:`-backed dep whose target container name or port doesn't
  match the defaults). Bridges into `Infra.ProxyOverride` and is read
  by `buildProxyRoute` via the same `proxyTargetOverride` path used for
  services.
- Advisory warnings for unknown YAML fields at config load. Typos
  (e.g. `whtch:` instead of `watch:`) or fields introduced by a newer
  raioz version now surface as `<file>: line N: field <name> not found
  in type …` on stderr instead of being silently dropped. Warning-only
  by design to preserve forward compatibility; a `--strict` flag for
  hard fail is tracked for a future release.

### Fixed

- `dependencies.<n>.proxy:` was accepted by the YAML parser but
  silently dropped — Caddy then routed the dependency through its
  image's default port (typically 80) regardless of what the user
  declared. The bridge layer now populates `Infra.ProxyOverride` and
  `cloneInfraEntry` propagates it through the workspace-merge path.
- Proxy port fallback for dependencies now consults
  `dependencies.<n>.expose[0]` when detection couldn't resolve a port
  and the legacy `ports:` field is empty. Previously a dep that only
  declared `expose:` would get a proxy route with port 0. `ports:`
  still wins when both are set, preserving existing behavior.

## [0.1.0] - 2026-04-14

First stable release. Complete rewrite from Docker Compose generator
to meta-orchestrator: raioz no longer generates compose files — it
detects runtimes and runs services natively under a shared network
with HTTPS via Caddy.

### Added

#### Core
- `raioz.yaml` as primary config format (services + dependencies).
- Auto-detection of 24 runtimes (Go, Node, Python, Rust, PHP, Java, .NET, Ruby, Elixir, Dart, Swift, Scala, Clojure, Zig, Gleam, Haskell, Deno, Bun, Make, Just, Task, Compose, Dockerfile).
- Zero-config mode: `raioz up` without any config file.
- `raioz init` auto-scans project and generates `raioz.yaml`.
- Host process lifecycle management (PID tracking, cleanup).
- Container runtime abstraction (Docker, Podman, nerdctl).
- Container labels `com.raioz.managed`, `com.raioz.workspace`, `com.raioz.project`, `com.raioz.service`, `com.raioz.kind` stamped on every raioz-created container. Shared deps omit `com.raioz.project` to signal workspace ownership.

#### Proxy & networking
- Caddy reverse proxy with automatic HTTPS via mkcert.
- `https://<service>.<domain>` for every service.
- Custom domain support (`proxy.domain`).
- WebSocket, SSE, and gRPC routing.
- Automatic service discovery with injected env vars.
- Workspace-shared proxy mode — when `workspace:` is declared, a single `{workspace}-proxy` Caddy fronts every project in the workspace. Routes persisted per project at `/tmp/<workspace>/proxy/routes/<project>.json`; Caddyfile is the union of every project's contribution. `raioz down` removes only the current project's routes and reloads; only the last project leaving tumba the proxy.
- `proxy.ip` optional field — pin the Caddy container's IP inside the Docker network. Default: `<subnet-base>.1.1` when `network.subnet` is declared.
- `proxy.publish` optional field (default `true`) — when set to `false`, the proxy does NOT bind host ports 80/443. Reachable only via its container IP, so multiple workspaces can run in parallel without port contention. Requires `network.subnet` or explicit `proxy.ip`. Linux-only.
- `raioz hosts` command — prints an `/etc/hosts` entry for the current project's proxy (container IP + every proxied hostname). Ready for `sudo tee -a /etc/hosts`. Trailing `# raioz:<workspace>` comment makes entries grep-findable.
- Interactive recovery menu when the proxy fails to start on an interactive tty (Retry / Skip / Cancel). Non-interactive stdin still hard-fails.

#### Configuration
- `network.name` and `network.subnet` optional fields in `raioz.yaml` — pin the Docker network name and subnet explicitly. String shorthand (`network: my-net`) also accepted.
- `dependencies.<n>.name` — literal container name override for a dep.
- `dependencies.<n>.routing` — opt-in HTTPS proxy route for a dep whose image matches the DB/broker heuristic.
- `services.<n>.proxy.{target, port}` — override detection when `command:` launches a compose stack raioz can't see.

#### Developer experience
- Multiplexed logs from all services with colored prefixes.
- File watching with debounced auto-restart (`watch: true`).
- `--attach` flag for foreground mode.
- Interactive TUI dashboard (`raioz dashboard`).
- Dependency graph visualization (`raioz graph` — ASCII, DOT, JSON).
- Volume snapshots (`raioz snapshot create/restore/list/delete`).
- Tunnel support (`raioz tunnel` — cloudflared, bore).
- `raioz dev` to hot-swap a dependency from image to local code.
- Package manager auto-detection from lock files (yarn, pnpm, bun).
- Air integration for Go projects with `.air.toml`.
- Workspace naming for Docker resource prefixes.

#### Operations
- Infra health checks with diagnostics.
- `raioz doctor` for system diagnostics.
- `raioz ports` to list port mappings.
- Pre/post hooks (`pre:`, `post:` in config).
- Dependency inference from `.env` files (DATABASE_URL → postgres).

#### Build & CI
- GitHub Actions pipeline with lint, test, and build (consolidated into a single `ci.yml`).
- goreleaser config for cross-platform releases (Linux + macOS; Windows planned).
- Integration test script.

### Changed
- `raioz init` replaced wizard with auto-scan.
- `raioz status` shows runtime type and PID for host services, and reports the correct state for shared/dependency containers (previously always showed `stopped`).
- `raioz list` shows live status for host services.
- Resource naming centralized in `naming` package.
- `.raioz.json` config deprecated with migration warning (`raioz migrate yaml`).
- Install script rewritten for goreleaser compatibility.
- Dependencies in a workspace are now container-shared (`{workspace}-{dep}`), not per-project. First `up` creates; subsequent `up`s reuse. `down` keeps shared deps alive while any sibling project still runs in the workspace; last project out tumba them.
- Certificates are namespaced per domain (`~/.raioz/certs/<domain>/`) and their SAN is verified before reuse. Prevents silent cross-domain cert reuse.
- Caddyfile global block uses `auto_https off` in mkcert mode (was `disable_redirects`). Stops Caddy from falling back to ACME on custom domains without public DNS.
- `raioz.yaml` now fails fast when a name appears in both `services:` and `dependencies:`.
- Proxy startup now pre-flights host ports `80`/`443` and distinguishes `EADDRINUSE` (real conflict) from `EACCES` (privileged port as non-root — not our concern).
- Proxy skips HTTPS route creation for deps whose image matches a well-known non-HTTP list (postgres, redis, mysql, mariadb, mongo, rabbitmq, kafka, etc.). Use `routing: {}` to opt in.
- `.raioz.state.json` is now always written on `up` (even for projects without host services) with project, workspace, `networkName`, and `lastUp` populated. Removed on `down` if project is empty.

### Fixed
- Resolve project name for proxy status and stop.
- `raioz down` no longer sweeps containers belonging to other projects that happen to share a name prefix on the same Docker daemon.
- Service containers with a user-supplied `command:` (e.g. `make start`) are now caught by the down flow via exact-name fallback (`<prefix>-<project>`).
- Caddy proxy no longer gets stuck in `Created` state after a port conflict — stale containers are removed before retry, and the failure is surfaced as an actual error instead of a passable warning.
- `DepComposeProjectName` now uses the active naming prefix instead of hardcoded `raioz-`, so `docker compose ls` matches the real container names.
- Errors from `docker stop` / `rm` during teardown are logged with stderr instead of silently swallowed.
- Proxy port preflight no longer emits false-positive `port in use` for privileged ports when running as non-root.
- Proxy port preflight now uses a TCP dial probe before attempting a bind — unprivileged raioz processes could previously miss privileged ports (e.g. :80) actually held by another process because `net.Listen` returned `EACCES`, which was mistaken for "probe inconclusive".
- `cloneService` / `cloneInfraEntry` in the workspace-conflict merge path now copy ALL orchestration-relevant fields (`ProxyOverride`, `Port`, `HealthEndpoint`, `Name`, `Routing`, `Expose`, `Publish`). Missing fields silently vanished on re-up after a workspace state mismatch.
- `proxy.IsNonHTTPImage` classifier moved to shared `internal/proxy/filter.go` and rewritten to match on the bare image name (last path segment before tag/digest) instead of substrings. `redis/redisinsight`, `dpage/pgadmin4`, `mongo-express`, and similar HTTP UIs that share a substring with their binary-protocol namesake are now correctly proxied.
- Workspace-shared proxy: `Reload` no longer runs `docker cp` (the bind-mount target is read-only and `cp` failed with "device or resource busy"). It writes the Caddyfile on the host and calls `caddy reload` — the bind mount propagates the file into the container automatically.

### Removed
- `raioz workspace` command (replaced by workspace config field).
- `raioz link` command.
- Override system.
- `docker-compose.generated.yml` generation.

---

## Pre-pivot releases

Earlier versions used `.raioz.json` to generate Docker Compose files.
That model is deprecated. Use `raioz migrate yaml` to convert.
