## [2.15.0](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.14.0..v2.15.0) - 2027-01-02

### 🚀 Features

- *(native)* Add auto-fallback to try another protocol when the configured one errors - ([dc9058b](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/dc9058b6e8d46ad231274fa42a0a4537bc687a95))

### 🐛 Bug Fixes

- *(docker)* Update permissions to allow non-root user to write to the data dir - ([f50d7cc](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/f50d7cccc0567c800f90647271939ab74a51d572))
- *(ui)* Use consistent font size in settings page for values - ([3419e64](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/3419e6401dbde6296b3263ca7a8c9e87961e21a6))
- *(ui)* Add toggle to hide skipped steps from the result timeline - ([1ffed64](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1ffed642defa1dec10c83394359c9abdd7eb0205))

### 📚 Documentation

- Explain how healthcheck notifications build their URLs - ([0f0435c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/0f0435c57bdb7393a18fa28069dfc7d63c4316f4))
- Remove link - ([631e9cb](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/631e9cba674a9a2e86e2e2438dd6afc32d20e5e6))

### 📦 Dependencies

- *(deps)* Update module github.com/italypaleale/francis to v0.4.3 - ([dfa1504](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/dfa150422c17e408b76bc478da3218943c04ff99))
## [2.14.0](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.13.0..v2.14.0) - 2026-12-31

### 🚀 Features

- *(speedtest)* Exclude blocked servers - ([db5f0da](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/db5f0da14a799e013bc45dd00a0e9d8d5f2ac49a))

### 🐛 Bug Fixes

- *(config)* Use plural for TEST_SERVERS to be consistent with BLOCKED_TEST_SERVERS - ([d7a93fe](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d7a93fec1d595ddee8fcac70c64ebf30d7abdce3))
- *(config)* Redact blocked server when unauthenticated - ([d20e26f](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d20e26f4680e3933227dd2da170c62880d19e5fa))
- *(speedtest)* Recheck saved servers on resume - ([999064a](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/999064a32f5d04b13eb8c6b50b12e3f746118199))
- *(speedtest)* Validate the blocklist at startup - ([491b463](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/491b46323bf7264fa2b5de728c0a87d0add69406))
- *(ui)* Add section to settings page to displays blocked server ids - ([aa6a411](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/aa6a411167a02029c483fe46f61a489ee7f2add3))

### ⚙️ Miscellaneous Tasks

- Skip typescript v7.0.0 - ([8d1614e](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/8d1614edf8c7156352b4bf51e599d1b914be4e44))
## [2.13.0](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.12.1..v2.13.0) - 2026-12-28

### 🚀 Features

- Add retry mechanism to speedtests - ([4fb0ffb](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/4fb0ffb09aca4c6335a1d4e0907414023c245b85))

### 🐛 Bug Fixes

- *(api)* Only return weather code for unauthenticated users - ([1dd29e1](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1dd29e1b881006bed4a4266805c20709317e7a9d))
- *(api)* Only return weather code for unauth users from timeseries endpoint - ([db4e267](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/db4e267ab1af4072b91a3453edb04bae6f0d412b))
- *(ui)* Show the run test workflow step as errored when the test failed - ([e5b6f31](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/e5b6f31aca7250d4af055e984444a401692e83dc))
- Allow configuring retry backoff timing to speed up tests - ([3f1641b](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/3f1641b2bf9214740c24b1e5fd96ab0d95cb08c4))

### 📦 Dependencies

- *(deps)* Update windowframe to v2.8.0 - ([e9bb8ce](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/e9bb8ce7072ca09a02ac9a8973e13c3313164a96))
- *(deps)* Update module github.com/adhocore/gronx to v1.20.18 - ([d62b168](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d62b16837a17bb2f94da5eeba67a30fbe631a5e2))
- *(deps)* Update module github.com/go-telegram/bot to v1.33.0 - ([f127620](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/f127620989c5a85b592d8d12d92806f5026393e7))

### ⚙️ Miscellaneous Tasks

- *(types)* Update types usage from generated client - ([5818273](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/5818273ae611b6e47b3cf83745b3b4e6f0a88a27))

### 🧪 Testing

- Increase deadline waiting for workflow completion - ([decc586](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/decc586eac8c9b1cc0050ebc4beaae2d4c66b84e))
- Update timeseries tests for weather anonymisation - ([b036bc9](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/b036bc99f5010f8be4e450a678b3fc6a0981f5d1))
## [2.12.1](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.12.0..v2.12.1) - 2026-12-22

### 🐛 Bug Fixes

- *(restore)* Add handling for floats/bools to be wrapped in quotes - ([593ece8](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/593ece8ebed87edaab19379dfd977d456977467b))

### 💼 Other

- *(speedtest)* Decouple speedtest endpoint from actor runtime - ([cb8dc85](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/cb8dc858b71370bbfd7bec78d6105460651fa5a5))

### 🚜 Refactor

- *(api)* Decouple config endpoints from actor runtime - ([7114f47](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/7114f4719fe5f42322f2a65945808027c4ab83eb))
- *(auth)* Decouple the api from the actor runtime - ([b10c5be](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/b10c5be8a33bd9420988ba08b87789dd6e213d0d))

### 📦 Dependencies

- *(deps)* Update module github.com/italypaleale/francis to v0.4.2 - ([47cdafa](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/47cdafab8e3f01874c143c52f28f960cf388bd86))
## [2.12.0](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.11.3..v2.12.0) - 2026-12-21

### 🚀 Features

- *(audit)* Added audit log storage - ([6375a69](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/6375a690cf408a8c7d484656874d6e984c6401b4))
- *(audit)* Added endpoint to list audit logs - ([91580fe](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/91580fe3a4e8f4359aed08d24401519036f0fb6b))
- *(audit)* Store snapshot of target object in audit record - ([a98d4e7](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/a98d4e7dcc4c1ba94175b43cd6820af9b35395b6))
- *(auth)* Persist authentication info in request context - ([76cd044](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/76cd0442ebf5ff7b5d658cc5ca2976b0b9413f52))
- *(ui)* Add table to view audit logs - ([791d76f](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/791d76f590707be2f21ed8dca43fa6929281e2f6))

### 🐛 Bug Fixes

- *(api)* Add audit logging to api routes - ([d12de5a](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d12de5aae8bbfc4f7cabb2e66f1595ce9fdf834e))
- *(audit)* Allow filtering list endpoint based on actions - ([4519194](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/4519194993089cb27624bab1a68d4a737ff29f6c))
- *(audit)* Log when the scheduled speedtest workflow it initiated - ([3d29a56](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/3d29a56232cc439bec5b1b9e4b9cba9ec7b6ebb1))
- *(audit)* Add logs for other actions - ([c5db8c2](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/c5db8c21cfc09856c28b35858e9630ac077748ba))
- *(audit)* Allow filtering list output based on actor type - ([056c1db](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/056c1db9c821aab819560675fe9369503e3f0e6f))
- *(audit)* Add to log when expired results are deleted - ([d073f05](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d073f05fa0a34e29dada8fc38d53708569644a58))
- *(auth)* Add the correct actor attr to session contexts - ([8f4584c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/8f4584cc828533929ed6a979e532364844fdb25b))
- *(ui)* Show audit logs table when auth is disabled - ([419e7cf](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/419e7cff5a042e80219de9c1369a0bee05ca81a3))

### ⚙️ Miscellaneous Tasks

- *(ui)* Re-generate api client - ([1d33fd4](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1d33fd400794938b92765751b3d5724de6ec523c))
## [2.11.3](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.11.2..v2.11.3) - 2026-12-20

### 🐛 Bug Fixes

- *(native)* Add option to cusotmise the protocol used for ping testing - ([682fcd0](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/682fcd03fbb243f1b74725cc7e079121e465ffa6))
- *(ui)* Show native provider config on the settings page - ([b44bf12](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/b44bf125c48e666dc7348ceba4095fc7c1f99bc5))
- *(ui)* Pretty links for current weather provider - ([509a854](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/509a854ac6d8397fff97c3854cfe9be40e219876))
- *(ui)* Pretty links for historical weather providers - ([27182d3](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/27182d3cdac5a27326ea63e16004ab2ebd54cfbb))

### 📦 Dependencies

- *(deps)* Update dependency @pinia/nuxt to v1.0.4 - ([025e056](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/025e056a8fc8f6d02795946339fc687faecce397))

### 🧪 Testing

- *(ui)* Update for new provider links - ([e24b445](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/e24b44522c0bbd08493f1a328a6ccf97c8247130))
## [2.11.2](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.11.1..v2.11.2) - 2026-12-17

### 🐛 Bug Fixes

- *(results)* Allow All Time option for timeseries data - ([cc28fbd](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/cc28fbddbcbedfaf93b975d79479c0d2cc86e506))
- *(ui)* Add overflow scroll to server list - ([828fc32](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/828fc328063c56a9dded5aa87c5809c26e9a9a64))
- *(ui)* Add optional column for provider in results table - ([544b1a9](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/544b1a9169b74bf57e2e79f588e9902efac55888))
- Add configurable options for native provider - ([185da6c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/185da6c6e33b55d264936ac6e58b5f0f9706f15c))

### 📦 Dependencies

- *(deps)* Update module github.com/italypaleale/francis to v0.4.1 - ([2d8c443](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/2d8c4438f972bf9d48bd636cea387d6c18109c35))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update config doc for new native provider options - ([9ce8f60](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/9ce8f60f3f334ebfb783ab81b051288f0d1324d2))
- *(ui)* Regenerate api client - ([62e8fb3](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/62e8fb304e496c26aeacdd0cda29a4f2e21c2574))
## [2.11.1](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.11.0..v2.11.1) - 2026-12-14

### 🐛 Bug Fixes

- *(native)* Populate native interafce output - ([a5f8878](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/a5f88785f73513764c5381c7b9b1c0405bcfe9d1))
- *(ui)* Use provider links for both config and results pages - ([779ff30](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/779ff303b0bcaa8a45679a76861afa121bef7d36))
- Show configured provider in the settings - ([e3a0916](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/e3a0916e82f7478d8d045d4e35797eca7a5dd690))
## [2.11.0](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.10.3..v2.11.0) - 2026-12-14

### 🚀 Features

- Add native library server lister - ([9b7f244](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/9b7f244d6b77dae0b4f45319c954c7bdb2b060dd))
- Added native test runner - ([50c14ec](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/50c14ec24a1c4c8a2f19b0565e8326c7399a764e))

### 🐛 Bug Fixes

- *(ui)* Stop importing old OoklaServer type - ([39b11e3](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/39b11e35a9878b6b722a1eaa5b10050260df8dd2))
- Use tcp mode for native provider ping tests - ([33d1aca](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/33d1aca0060f6fcb93147f111950dfd15d341e8f))
- Store provider type in the raw output - ([3525fb6](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/3525fb6665c56ff89338134da99d160cf7ce1a15))
- Use own http client elsewhere as native library mutates stdlib default transport - ([0f81163](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/0f811637c55d28ef882a551c026c536e9336673d))
- Don't show false provider for failed tests - ([07b9b1b](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/07b9b1b5437f8aaf1f2e994d135132f7ac25f414))

### 🚜 Refactor

- Move ookla package to speedtest to allow for alternative providers - ([7439ce8](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/7439ce8b752512106252315741e3dd9c04b9d840))

### 📦 Dependencies

- *(deps)* Update module github.com/go-telegram/bot to v1.32.0 - ([9a8b068](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/9a8b06828269f9f6b957e268fb6faa3401f80bd6))

### ⚙️ Miscellaneous Tasks

- *(docs)* Add info about choosing alternative providers - ([f6c915a](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/f6c915a267dfcc498232ca8c3f7cab4616d62a49))
## [2.10.3](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.10.2..v2.10.3) - 2026-12-13

### 🐛 Bug Fixes

- *(auth)* Don't write multiple responses to echo - ([bdb7c32](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/bdb7c32fbf090b21a296b8b20a01ab513211ba05))
- Store server id for failed runs - ([cbd145b](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/cbd145b1e49fb5867b8e72139a741c4211a6bb05))

### 📦 Dependencies

- *(deps)* Update module github.com/italypaleale/francis to v0.4.0 - ([f23a28d](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/f23a28d831432977ea66a016eec2187337134206))
- *(deps)* Update windowframe to v2.7.7 - ([256459b](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/256459b03b054c2e4804f245ad9e61ac2ff9de5b))

### ⚙️ Miscellaneous Tasks

- Log selected server id - ([2a484d7](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/2a484d70ddbe91dfb0e22fd6f75e645977c38483))
## [2.10.2](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.10.1..v2.10.2) - 2026-12-12

### 📦 Dependencies

- *(deps)* Update module github.com/labstack/echo/v5 to v5.5.0 - ([1c0a972](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1c0a97232caf6546c3a9f016dd6e2c07dc651a47))
- *(deps)* Update module github.com/adhocore/gronx to v1.20.17 - ([c551570](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/c551570e3b15b041e6135aa4d8f144834c2d2e94))
- *(deps)* Update windowframe to v2.7.6 - ([bc25efa](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/bc25efa3c9939b13f26dcb628ea2e388d058ac0a))

### ⚙️ Miscellaneous Tasks

- Update go version in go.mod - ([41ed621](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/41ed62118d20a5701508b965705e4141f587e9a7))
## [2.10.1](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.10.0..v2.10.1) - 2026-12-06

### 🐛 Bug Fixes

- Build the Go binary for the target architecture - ([7cb0a42](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/7cb0a42a51cca79872ffdcd246f31d760c5ee2ef))

### 📦 Dependencies

- *(deps)* Update module github.com/adhocore/gronx to v1.20.14 - ([603bc05](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/603bc057f84c297ed6faeef47a35b39146204320))
- *(deps)* Update module modernc.org/sqlite to v1.64.0 - ([46e5a4a](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/46e5a4a6d9c034be5671c2db8b22b60fe9221899))
- *(deps)* Update module github.com/italypaleale/francis to v0.3.0 - ([847bc01](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/847bc01476129bb5aa90a575f186b985291b92f3))
- *(deps)* Update module github.com/go-telegram/bot to v1.31.1 - ([45ad670](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/45ad6704d979ba72957e5834d8d7c770a7d69b36))
- *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.22.0 - ([adf0f22](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/adf0f2283bdd16e7bda7bb4596382b640fb41b82))
- *(deps)* Update module go.opentelemetry.io/otel to v1.48.0 - ([036f5b0](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/036f5b06b84e482db8e98bd9a0090c78444f5f1c))
- *(deps)* Update module github.com/adhocore/gronx to v1.20.15 - ([542530f](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/542530f963c0d2eb994fd86340956d43836245f9))
## [2.10.0](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.9.2..v2.10.0) - 2026-11-27

### 🚀 Features

- *(ui)* Add weather overlay to the graphs - ([7f54c45](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/7f54c45662ee09e952c35869be0da2a108bc82e9))
- Add WMO weather code mappings - ([f621e8a](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/f621e8a0336f2fdeafab5df75625d56f414d2538))
- Add database models and relationships for weather data - ([cea4059](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/cea4059977d35d524c1e22153e867d12cf76ef32))
- Add openweathermap provider implementation - ([cdc928e](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/cdc928e98f4731788672c466716693f74c55ed75))
- Add openweathermap provider for current weather data - ([17ac683](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/17ac683c0ec2dbf8ad995f3e0d49e7d6046e1397))
- Add optional weather data step to test workflow - ([f694ca7](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/f694ca7d8d6e0721ec261fcc3ab79a14314ef742))
- Add endpoint to get current weather data from provider - ([d650ddb](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d650ddba58070e6cfec48ad92ff9aa3883b545bb))
- Add provider for backfilling historical weather data - ([5bc5f91](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/5bc5f91ec49718394dd079682ccef5808f4601d9))
- Add job to backfill historical weather data using configured provider - ([3623c28](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/3623c2859d1410e9ebeb10d3ffa62e66225a7601))

### 🐛 Bug Fixes

- *(ui)* Add pretty names for weather-related workflow steps - ([f6b0882](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/f6b0882beaba7480834b5922691a1d4cb627a6f8))
- *(ui)* Add interface to get current weather data - ([3b006ab](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/3b006ab8901abf0a3a0ba29cac823014d11be076))
- *(ui)* Show weather info on the results page - ([d319997](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d3199978ead348b60f416809ffb83157603b926e))
- *(ui)* Add action to trigger weather backfill - ([89da5da](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/89da5da54218dba6345c302a55718593b8ddfb5d))
- *(ui)* Allow toggling visibilty of weather overlay in graphs - ([b961d79](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/b961d79644f7e13f6c0db1c3d588c48329f7d8e3))
- *(ui)* Better handling of backfill button state - ([395b66c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/395b66c4986c3a00847fc06c15f27233cef3370b))
- *(ui)* Show weather config in settings page - ([ac9ddd8](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/ac9ddd8dc90a34626765d1458a62385eb60eb6cd))
- *(ui)* Placement of weather overlay on the graph - ([1491c7c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1491c7c2d52acef8c40b34ae213ee8213e09e658))
- Add jsonschema for weather code - ([f538f5a](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/f538f5a21312abb95dfedd84e5a69c0fd110f833))
- Add weather data to api responses - ([ed5f7e0](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/ed5f7e09e5119b5321a1b19db83a52a3b62bc4fb))
- Handle throttling in historical data backfill job - ([41d9eb0](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/41d9eb0e9d433d5b62406aabd0331d7d34bcfa19))
- Add handlers to check status of, and trigger weather backfill - ([a8efe5a](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/a8efe5ac3599ef3ca53db36f9039af531370af97))
- Periodcally flush backfilled data to the db - ([6851a38](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/6851a387a4fb913712afc9767b1d5c3c9ede6ab3))
- Redact long/lat in unauthenticated config responses - ([5053101](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/5053101324d451495215fcbea3d0317c644a2504))
- Add timeout to store weather data step - ([12bd847](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/12bd847187e7600e719e39f12b612f2b8ff6b179))
- Hard-delete failing for results with weather data - ([28998e5](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/28998e5b1343341b01c8d23a81ec1b32275e7775))
- Bump workflow version - ([4cc3bf1](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/4cc3bf1735daa4980698b5d7f11e1f951538983a))

### 📦 Dependencies

- *(deps)* Update module github.com/adhocore/gronx to v1.20.11 - ([de1d3f4](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/de1d3f4ce05ba43abaa02d74e09a1a34be7b9d1e))
- *(deps)* Update module github.com/go-telegram/bot to v1.31.0 - ([f8402f8](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/f8402f8ec5244d8e4f50f4b89f7b5b8b26951a26))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update config docs with weather config info - ([19de2f4](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/19de2f4e7d70620b2fa8562bceb5775319263cef))
- *(ui)* Pnpm update - ([0c67e63](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/0c67e63a1326bc86612257c1a3dcf2d7d7101770))
## [2.9.2](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.9.1..v2.9.2) - 2026-11-24

### 🐛 Bug Fixes

- *(ui)* Add latest version check to changelog link - ([37cfffc](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/37cfffc4ed3ffe8cae8801b0dc28621c3cae1bd5))
- Use a singleton actor to share server list cache between instances - ([90d1a02](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/90d1a024f213938470020ca6e1394bb815eca768))

### 📦 Dependencies

- *(deps)* Update module modernc.org/sqlite to v1.63.0 - ([7f9c4eb](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/7f9c4ebea530abaa82cb0719ae6f9b69b4d2b49f))
- *(deps)* Update module github.com/adhocore/gronx to v1.20.9 - ([44eac74](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/44eac74f1eb974b94015389f4260312ef6ae8808))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update readme with correct docker registry - ([122acd9](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/122acd93bb4a7588bb69e1678e1e868bf15f7047))
## [2.9.1](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.9.0..v2.9.1) - 2026-11-21

### 🐛 Bug Fixes

- *(ui)* Data race in DataLoader - ([6f3afb5](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/6f3afb5baf33c974394bd589e3c5f5ad47807bfb))

### ⚡ Performance

- Cache list server output for 30 mins - ([ccfe49b](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/ccfe49b7c7a5e933683da75bd0d775720f8a8718))

### 📦 Dependencies

- *(deps)* Update module github.com/labstack/echo/v5 to v5.4.7 - ([734d7c1](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/734d7c176155bb6ca9dbe090f1e7cbb7913c372e))
- *(deps)* Update module github.com/adhocore/gronx to v1.20.8 - ([7b38594](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/7b38594d669774cf8981a55c5f76722d2038b3a8))
- *(deps)* Update module github.com/go-telegram/bot to v1.30.0 - ([0b738e2](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/0b738e23e40642969b345e49318a985fe3caf71e))

### 🧪 Testing

- Assert result and metrics get updated on run - ([8d8f451](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/8d8f451237041c340f5d87ca5879da8848256546))
## [2.9.0](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.8.3..v2.9.0) - 2026-11-18

### 🚀 Features

- *(ui)* Add modal to show nearest ookla servers - ([85512bb](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/85512bb0ae733b8d19b10a151c8001e0c3989839))
- Add endpoint to list speedtest servers - ([fba0bfd](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/fba0bfdc559652199c4ddf091518bf78610e9272))

### 🐛 Bug Fixes

- Add spans around exec calls - ([94f3bfa](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/94f3bfa3def0d7c7d459378d1c9a3c598f46cafd))
- Improve server list error handling - ([1e5fc33](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1e5fc336a65aab47051e27512992ec264d2bb03e))

### 📦 Dependencies

- *(deps)* Update module github.com/go-telegram/bot to v1.29.0 - ([3478577](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/3478577f355f384e94a43f79fb35f14d602a081a))
## [2.8.3](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.8.2..v2.8.3) - 2026-11-16

### 🐛 Bug Fixes

- Revert typescript upgrade - ([b9abef9](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/b9abef936c6c84ca870aaeacd3aed4e03e847c78))

### 📦 Dependencies

- *(deps)* Update module modernc.org/sqlite to v1.62.0 - ([6492054](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/6492054387b37d756d2a283d85d4e7dcc7130b81))
- *(deps)* Update module github.com/go-telegram/bot to v1.28.0 - ([381362d](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/381362df47bab75350473f414ff8fae53516963b))
- *(deps)* Update module golang.org/x/oauth2 to v0.38.0 - ([22a0c4b](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/22a0c4b0befc5cc67f90c1fbf096eb7e9b316e15))
- *(deps)* Update windowframe to v2.7.4 - ([731fb3d](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/731fb3d218f2e4163bb70b8f14230e959f41191c))
- *(deps)* Update module github.com/adhocore/gronx to v1.20.7 - ([7b09222](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/7b092224d5490d10c4bbb01394e84624d526d4a3))
- *(deps)* Update module github.com/slack-go/slack to v0.36.0 - ([c6fdffe](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/c6fdffebf58bb9b9de195341d513b1cf141e5945))
- *(deps)* Update module github.com/labstack/echo/v5 to v5.4.6 - ([30bdbff](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/30bdbff66dc4cdaea39e7aca20bc3c44726fb141))
## [2.8.2](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.8.1..v2.8.2) - 2026-11-06

### 🐛 Bug Fixes

- Redact more data for unauthenticated users - ([af0443c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/af0443c93d0fbd315099d5f743f583d1a4336972))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update changelog to categorise dependencies separately - ([8720c5c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/8720c5c54a26f5cc2e35ac6e4228a34bac1b5fed))
## [2.8.1](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.8.0..v2.8.1) - 2026-11-05

### 🐛 Bug Fixes

- *(ui)* Add option to configure which columns display in results table - ([4b984dd](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/4b984dd267a48aebbe8b665eedcf222cad707788))

### 📦 Dependencies

- *(deps)* Update module github.com/italypaleale/francis to v0.2.1 - ([1e1d708](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1e1d708127fd38e9b2a768567a6eeca85ca3cb9f))
- *(deps)* Update module github.com/go-playground/validator/v10 to v10.30.6 - ([d8c9cae](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d8c9caeafc2697e1211fd99cba6d35c7e733dba8))
- *(deps)* Update module windowframe to v2.7.1 - ([2e067bf](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/2e067bfc8596935b3cb534228122fc93eeb633c5))
- *(deps)* Update module github.com/slack-go/slack to v0.34.0 - ([1370dbd](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1370dbd293d0339d8bc7e501b8befdd02ccc7b5a))
- *(deps)* Update module github.com/henrywhitaker3/windowframe/v2 to v2.7.3 - ([cca46a4](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/cca46a4d32300b49bbf3f33e1ad9ae6d70ba0582))
- *(deps)* Update module github.com/adhocore/gronx to v1.20.6 - ([bee0fdc](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/bee0fdcbb5b78e0a707835dd85c7464993641f31))
- *(deps)* Update module github.com/slack-go/slack to v0.35.0 - ([487de9f](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/487de9ff913d6c586c5b4f7f005378144f622079))
## [2.8.0](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.7.2..v2.8.0) - 2026-11-01

### 🚀 Features

- *(notifications)* Add gotify support - ([692c224](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/692c2242155a86743ebbc0e4ad261f0401d4a3d9))

### 🐛 Bug Fixes

- *(notifications)* Allow configuring headers for webhooks - ([10029b9](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/10029b9bb7fb933fff85ede417dce50d1a7c3d8f))
- *(ui)* Use completed at instead of zero-valued started_at for skipped workflow steps - ([4afa2cf](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/4afa2cfa11389cec95bd32de180cf8882610f299))

### 📦 Dependencies

- *(deps)* Update module github.com/labstack/echo/v5 to v5.4.4 - ([557dbe9](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/557dbe96673d3ce1d7170f6d25615d4065749362))
- *(deps)* Update module modernc.org/sqlite to v1.61.1 - ([76ea09d](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/76ea09d33e4534e632270395cd754ebfc63fbee2))
- *(deps)* Update module github.com/slack-go/slack to v0.33.0 - ([1717c1a](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1717c1a807c7d511e7387c7ba3e3772f17bbdc4b))

### 🧪 Testing

- Use correct shape for mock config - ([96daed4](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/96daed4a87e4017c066b26094415383480f47108))
- Fix flaky actions spinner test - ([68d8526](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/68d85261a20acd8eb773b039dc6becdcdff705b7))
## [2.7.2](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.7.1..v2.7.2) - 2026-10-29

### 🐛 Bug Fixes

- *(config)* Allow comma-separated server ids - ([4905138](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/4905138b0be35b5c19781c86552275879f479450))
- *(ookla)* Pick random id from configured servers - ([0142748](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/0142748461dd8a88d3726386523bf645ae5b74c8))
- *(ui)* Add handling for multiple configured server ids - ([2434155](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/24341558838e5ff89cbc5047026f6d408c97f3a9))
## [2.7.1](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.7.0..v2.7.1) - 2026-10-29

### 🐛 Bug Fixes

- *(notifications)* Track notification history to stop repeated notifications when a single channel fails - ([d6bf9b0](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d6bf9b07f26096bd0cafa2173089cf83ba18b90e))
- *(notifications)* Filter out channels when they are not configured for the phase - ([ce07a67](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/ce07a67ed4c918198c2257f7da1352f43ef76309))
- *(notifications)* Add logging - ([a649282](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/a649282dd630e0858b05876789709ce9ad429647))

### 📦 Dependencies

- *(deps)* Update module github.com/slack-go/slack to v0.32.0 - ([d5bf856](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d5bf85621f557ba03e65eafa77f0ef35b5a4378d))

### ⚙️ Miscellaneous Tasks

- Remove duplicate tests - ([b4afdd3](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/b4afdd379f75d475ab93bb5caa8f2cc5ce89ebe6))
- Remove leftover comments - ([656ad2c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/656ad2c7686a895052c219635c4c2a31e001d6c3))
## [2.7.0](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.6.2..v2.7.0) - 2026-10-27

### 🚀 Features

- *(notifications)* Add slack notification channel - ([44ff29c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/44ff29ca30e7d5f95638fea4c31db26fdf15d086))
- *(notifications)* Add discord notifications - ([7ff632f](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/7ff632fb029c979e50fd8a6e16482c3a98d11e33))

### 🐛 Bug Fixes

- *(api)* Redact more server info for unauthenticated users - ([a2ae03c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/a2ae03c03bf8fc31c8b4be9800491eb176723123))
- *(notifications)* Use constants for standardised message titles - ([60f99d2](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/60f99d2911f2d433bd812cf8a19df1aa5dcf2eba))
- *(notifications)* Use constrained context for discord and slack notifications - ([f9dff72](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/f9dff72d5217272a3d3b29a6c06ffdac9f7d115e))

### 🚜 Refactor

- *(test)* Use testify instead of manual assertions - ([642f58d](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/642f58d8e4644bc1b5a286cbf319847ab95efdae))

### ⚙️ Miscellaneous Tasks

- *(docs)* Add info on new notification channels - ([3b6aa3f](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/3b6aa3f6c5744fff86714218e2423fc02c0a054a))
- *(docs)* Update openapi schema with auth info - ([30dd18f](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/30dd18f59acffa42bdc34906b04b27963c445d9b))
## [2.6.2](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.6.1..v2.6.2) - 2026-10-27

### 🐛 Bug Fixes

- *(api)* Redact more server info for unauthenticated users - ([c1451b3](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/c1451b332364964dd363e7084e73913b6ea22d1b))
- *(ui)* Nicer title and description for pick server step - ([7659674](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/76596749d0adaa013ce80edda1cf69ed06b998bb))
## [2.6.1](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.6.0..v2.6.1) - 2026-10-27

### 🐛 Bug Fixes

- *(ookla)* Pick random server from nearest list when one is not configured - ([2329ba4](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/2329ba43a682e8a1f68a9dcfbb49587fdb60de2d))
- *(runtime)* Add optional runtime management api activation - ([f517be4](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/f517be4e94a55a523a2932dc1ad2f87e24dc74ac))
- *(ui)* Replace vue default favicon - ([4ea508f](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/4ea508f8e94e61a0eba1ce47e5a8bbb39bb74ae8))
- *(ui)* Result delete button not working in table view - ([83c96c0](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/83c96c0d1f96626ccf921b7390a013a6a6c3205a))

### 📦 Dependencies

- *(deps)* Update module github.com/italypaleale/francis to v0.2.0 - ([fdecc67](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/fdecc67a88981940d4c3f8d47e9d086112b9a294))

### ⚙️ Miscellaneous Tasks

- Better handling for interrupts when running locally - ([313051e](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/313051e93fbb34e5de9afc94a81ca61fe85850de))
## [2.6.0](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.5.0..v2.6.0) - 2026-10-26

### 🚀 Features

- *(notifications)* Add telegram notifications - ([4ec99af](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/4ec99af7de14ff0397c4b655812c03421894780c))

### 🐛 Bug Fixes

- *(api)* Sanaitise raw output instead of nulling it - ([22ac945](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/22ac945e84d04c9f4e4ec8605f52e67e286752c8))
- *(compat)* Added a ltest result handler compatible with gethomepage v2 widget - ([5e8d443](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/5e8d443d3d53b4a76c6c874959b55727d5af57c1))
- *(telegram)* Update message formatting - ([6743e00](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/6743e00488796086abc57b49b2af4e1ca43fa1b5))
- Skip telegram GetMe call on bootstrap - ([62d536b](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/62d536b7d8325ed44c8852b656192f86376fc0da))
- Redact telegram details in notification errors - ([d9a7aef](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d9a7aefa182b615d15b5cf3cb8e3ca34c789f1b4))
- Add handling for negative bits to human values - ([92e4de4](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/92e4de4dc2e35dffb35076aa252dd90dc5122211))

### 🚜 Refactor

- *(api)* Use new helpers for middleware auth status - ([4f641be](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/4f641bebe5769c17d71268d7178e9b647defa140))
- *(notifications)* Split webhooks and errors into own files - ([eec7396](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/eec7396edaa386e1cdbbabd9068a3c5e8e573142))

### ⚙️ Miscellaneous Tasks

- *(docs)* Add info on telegram notifications - ([11644dd](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/11644dd0b69f5f043eb08dce73bcdaaf68652fe0))
## [2.5.0](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.4.5..v2.5.0) - 2026-10-26

### 🚀 Features

- *(result)* Add api handler to restore legacy json backups - ([1baad7e](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1baad7e95f022540fe42c67c80beacd0c0a80d20))
- *(results)* Add function to batch restores of results with de-duplication - ([8c79de8](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/8c79de8e40e06d98caa18790d9daf003591b02c9))

### 🐛 Bug Fixes

- *(results)* Skip restoring results with a zero created_at field - ([aac576b](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/aac576bf8d05394e92a08b2f49e5f7c588c4e16b))
- *(results)* Chunk existing timestamp lookup - ([95c4bd6](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/95c4bd66fb0821baab213b5ec25ca84c4166898a))
- *(ui)* Add a restore action to the settings page - ([b939131](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/b9391319f33bf64ffb894046fcb0538c1543d7e2))

### ⚙️ Miscellaneous Tasks

- Update readme with example docker compose - ([1ecfbe5](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1ecfbe5867e82abb89d2ccee557141cbac5cc16a))
## [2.4.5](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.4.4..v2.4.5) - 2026-10-25

### 🐛 Bug Fixes

- *(api)* Add operation ids to spec handlers - ([7aa4553](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/7aa45531bd1973485963f2631b174a7e27d99924))
- *(api)* Add openapi spec definitions for enums - ([d9d5cdb](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d9d5cdbfb26d4e8425805c86548d716ce4320b70))
- *(api)* Remove local replaced module - ([e360236](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/e36023619ebf855667eeb09f2bc22627cc678f04))
- *(ui)* Light mode raw result syntax highlighting - ([4f0a00c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/4f0a00cec8b24c61fe27f9a40292b82592377128))
- *(ui)* Run button navigates to result when test is in progress - ([12fb4e4](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/12fb4e45556a96e257a4d3247029289b93b4003a))
- *(ui)* Use new generated client types - ([22d8423](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/22d8423fb34d41d04ecee2bea66e39c2b454cfc6))

### 📦 Dependencies

- *(deps)* Update module modernc.org/sqlite to v1.61.0 - ([0c5bff1](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/0c5bff16586ee2afcb90eddabb2cb598ee61c184))

### ⚙️ Miscellaneous Tasks

- *(ci)* Tag ordering to still trigger - ([0449538](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/04495389ebadc40b7962f7aa45c2339ba8cd9157))
## [2.4.4](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.4.3..v2.4.4) - 2026-10-25

### 🐛 Bug Fixes

- *(db)* Use a non-cgo slite driver - ([9a13da2](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/9a13da224ac395621df324f80bd90c28b73673b1))
- *(ui)* Clean up typecheck errors - ([a78413a](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/a78413a0eb2ff989a13947276a875713be0360ad))
- *(ui)* Add syntax highlighting to the raw result - ([2f90cea](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/2f90cea6c5010ca017810ccc441515a9629e05cb))

### ⚙️ Miscellaneous Tasks

- *(ci)* Skip ci on changelog push - ([d9a0657](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d9a065737279935227eed348453b18ba81b205fa))

### 🧪 Testing

- *(ui)* Add a bunch of tests against a mock api - ([0cb2b02](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/0cb2b02c1a927b76d266158f14a7e01cc68c33ad))
- *(ui)* Add tests for when auth is enabled - ([0653239](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/0653239bb43f1891318820a2cf1fa07e556c6266))
- Added playwright commands - ([d5f370e](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d5f370e8c2bcd069afb4b3a83f41f018f5add04c))
## [2.4.3](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.4.2..v2.4.3) - 2026-10-25

### 🐛 Bug Fixes

- *(o11y)* Add otel metrics to prometheus registry - ([eae95e3](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/eae95e3afc1ecf94015a7e32213560acf75f6432))

### 📚 Documentation

- Update README.md - ([ea051dc](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/ea051dc383b13d2b32f59f1ec903e3be4f15f476))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update changelog - ([bf0505c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/bf0505c8eda43f5a50004c0a7be124384b954fe5))
## [2.4.2](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.4.1..v2.4.2) - 2026-10-24

### 🐛 Bug Fixes

- *(results)* Json - struct tag stopping raw output being shared in workflow outputs - ([fdb0962](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/fdb09625aabe7b1faeadf38cc0586d50fcfa96a9))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update changelog - ([6ed2e19](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/6ed2e1951858246bb4b62b7c10c16237abde0a56))
## [2.4.1](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.4.0..v2.4.1) - 2026-10-24

### 🐛 Bug Fixes

- *(auth)* Tighten middleare failure modes - ([807fc01](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/807fc01238e88b65e46ca5ea1aef1095d76a17d8))
- *(db)* Open postgres connection with slog logger - ([fc723a9](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/fc723a93c7e4191017a0707c83291a1b0a05f251))
- *(results)* Store raw result output and display it - ([b953c4e](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/b953c4ef433591086318774be3ffbeaa2aeaf1b8))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update changelog - ([63ded00](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/63ded006c757bd04cbb854fa19c08ba2c6bb3820))
- Run tests on pushes to v2 to cache go mod and builds - ([c8f937a](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/c8f937ac61629198e8ba0c11a81aa2d1c53c90ca))
- Upload test coverage reports - ([972cc84](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/972cc8471b9b67d28a229b631ea522b348b8331b))
## [2.4.0](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.3.0..v2.4.0) - 2026-10-24

### 🚀 Features

- *(config)* Added config for webhook notifications - ([ac4f4bd](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/ac4f4bdfdfcfc361686c9606a08820d0cf2b6a84))
- *(notifications)* Add workflow support for multiple notifications and phases - ([0f85cad](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/0f85cadd0a6c1f7ea33e98f770d33aaa491c90fa))

### 🐛 Bug Fixes

- *(config)* Notification url parsing - ([65a6285](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/65a6285fd48cc6329c2ce4d0a7a13f9f8509d093))
- *(notifications)* Assert http(s) scheme to the configured url - ([4d4c35e](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/4d4c35e4d6b656317bf9b8293a401f477cc9f4b0))
- *(ui)* Update timeline for new speedtest workflow - ([fd2affa](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/fd2affad597700b9f58c13fbcb583d29d4a598ea))
- *(ui)* Add card to settings page to display configured notification channels - ([d4313ed](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d4313ed6f20ae1657c2ca387034a61e103e5e742))
- *(ui)* Add handling for null response from notifications endpoint - ([b3cc0a9](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/b3cc0a9f2241cb986f11e626d004ce129620985e))
- *(workflow)* Mark failed healthchecks as optional - ([3f31388](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/3f31388d44f8e957f136e08e5f537d19462bc01f))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update readme and add some docs - ([fa13268](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/fa13268dc2cb6d2637a61551f2d7f38f4f2c1391))
- *(docs)* Update changelog - ([c294186](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/c2941866f1348d981d00a678085455913f3c3ec3))
## [2.3.0](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.2.4..v2.3.0) - 2026-10-24

### 🚀 Features

- Move to workflow based speedtest runner - ([dbdc013](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/dbdc013d790ef8fcb2b50c2eb1105ddb73023f92))
- Display timeline of the run workflow in the results details page - ([38f7ed8](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/38f7ed8940a320ee613fc96fb0eb57ac7f50182b))

### 🐛 Bug Fixes

- *(ui)* Remember results table page - ([59bd3f8](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/59bd3f8bd7e4c20f84c39351166b13ab81f5ac02))
- *(ui)* Poll for fresh result data when it is not complete yet - ([1f4e231](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1f4e231b6f976ebaae9e0f457ec6e3d5cc79b0bf))
- *(ui)* Nicer view of steps in the timeline - ([4e7d156](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/4e7d15644e262ea70fcee441b7d9cc95f1cbb266))
- *(workflow)* Don't block running when healthchecks fail - ([7ec9ec6](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/7ec9ec68805e7fb6bff245d7ab1e39a77483f556))
- *(workflow)* Error logging in failed run - ([bc898c4](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/bc898c422a341be763dc7db04750531e863e3760))
- Close healthchecks response bodies - ([e74bbfe](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/e74bbfee39eeac1e45da36bf43f2cf0665e86edf))
- Cleanup dangling result when workflow fails to start - ([82a7b1b](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/82a7b1bf2db20b402759b9263f4540939452dcee))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update changelog - ([a127a44](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/a127a44c4492b0c54fe84cc93f2d28f8989e7398))
- *(test)* Update step name - ([2f9190f](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/2f9190f68f344a167a581a8b98cd4cbc5d18dde6))
- *(test)* Don't persists git creds - ([47e1e1e](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/47e1e1ef8b5e10d6aab6cb679fdd7d9e9b44c4e7))
- Add lint job - ([fefe7f1](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/fefe7f11ed162ebd615710ef11585233d241c361))
- Add ui build job too - ([a300ba8](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/a300ba8d9012faf252a465c917e627d5aae96705))
- Add ui build job too - ([d9c796b](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d9c796b1e1d30164a024cca0bfe1742ef58d67bc))
- Add lint job - ([dc07830](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/dc0783042ce408c47a8864680a96fbed74d870a1))

### 🧪 Testing

- Add workflow testing - ([772176f](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/772176fd8c1a34ec1aef5f6e2810aa244437ed2a))
- Update tests to ensure workflow continues on healthcheck failure - ([c29d7e9](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/c29d7e9e07c93610ae1eaf0b2105643cee4c27eb))
## [2.2.4](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.2.3..v2.2.4) - 2026-10-23

### 🐛 Bug Fixes

- *(api)* Log requests at debug level - ([8d31fe9](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/8d31fe9ea6c7914a0b10a885d50259e2fb9f9613))
- *(api)* Add handler to delete individual test results - ([5fc7a0e](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/5fc7a0e9e45d19b61eef5d4730aa13ef16c7a1f1))
- *(auth)* Admin settings broken when auth disabled - ([cc6fdaa](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/cc6fdaa2b1b0384ba9a793a31c1f345d66d45d5c))
- *(ui)* Add link to changelog - ([5dd0be4](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/5dd0be44dfc664c9bfc180bfde07b0305b77eaa8))

### 🚜 Refactor

- Move repeated service name to constant - ([3b11de3](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/3b11de39aac0dfa0a2cf5d3e8a1a40bc9c37b821))

### ⚡ Performance

- *(auth)* Cache oidc config and sigining keys - ([7e658c5](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/7e658c52a8b990c00aa4091c7ee9bc40c6b2ab81))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update changelog - ([d688d64](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d688d6447443359acbcd8ff754b52d42ab0e7309))
## [2.2.3](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.2.2..v2.2.3) - 2026-10-23

### 🐛 Bug Fixes

- *(ui)* Nicer date formatting - ([9c2ec5f](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/9c2ec5f7625fcd3fd7810f4db7f9d1d7befa58cf))
- Add endpoint to purge results with errors - ([9830262](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/983026284f386dfd545016c882218ddf99b034a8))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update changelog - ([689b22c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/689b22cdd68db5a53e290392223cfd79509659da))
- Update git cliff version - ([f57d129](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/f57d129e6e43c655153f8145252e1812c37934af))
## [2.2.2](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.2.1..v2.2.2) - 2026-10-23

### 🐛 Bug Fixes

- *(auth)* Keep sessions for 7 days - ([fa0e6c6](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/fa0e6c688986b29146b72a1b4ff161f8190bae1e))
- *(retention)* Optionally remove results older than x duration - ([b753a0f](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/b753a0f3bffcc5f191740ef45d3f84f10b7e68ab))
- *(ui)* Add dropdown for stats time range - ([796c641](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/796c641be1f37721f7146659546e58f6c7758758))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update changelog - ([ebd846d](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/ebd846d2103a0ea2d4006efd027bdf9386b2cde0))
## [2.2.1](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.2.0..v2.2.1) - 2026-10-23

### 🐛 Bug Fixes

- *(ui)* Text box showing created token light mode - ([4575f45](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/4575f453ef958067a27ac381c016fe4b57107c5f))
- *(ui)* Hide points from the graph - ([1ea6b57](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1ea6b57d68f18f5724e64f2afcf195251c242543))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update changelog - ([d31fada](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d31fadacbf5aff4fe8e100ec3b415f485adf1ca6))
## [2.2.0](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.1.4..v2.2.0) - 2026-10-23

### 🚀 Features

- *(auth)* Add http handlers for oidc auth - ([6406773](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/6406773198cf332028aaad372efbbc22309f7c3f))
- *(auth)* Added oidc auth session actor - ([4e82768](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/4e827689578716062f18d5d22423bbba39552008))
- *(auth)* Add backend handling for api tokens - ([cde17a4](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/cde17a47514b76757f497af6ffe69a004e3803fa))
- *(auth)* Added auth token middleware support - ([92a3ab4](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/92a3ab49e6388c2c8a54e91d55330d4daa3613e6))
- *(ui)* Gate speedtest run behind auth - ([29637fd](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/29637fd4bacec95439adc8b8a9e11a4fa4e689d4))
- *(ui)* Add crud for api tokens - ([e52c023](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/e52c0238f377605f41a33959ab44c31e4bf9724d))
- Add login handler - ([b1737c2](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/b1737c290536f16b3c1c75b7722fdd6f4c204385))

### 🐛 Bug Fixes

- *(auth)* Add dependencies for oidc - ([68eff68](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/68eff687e79228546d180e53368bca5ebfd70fa7))
- *(auth)* Add authz for admin-only endpoints - ([4f8b56d](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/4f8b56d98643bcc36ccf5423e087675fd3458bae))
- *(auth)* Update group data when a token is refreshed - ([7bb9823](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/7bb9823fc51164531fad5ba4a8325212f84758dd))
- Add metrics for ping/up/down - ([5ebd92b](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/5ebd92bb0be53f4c704320b6fe380f1e2c2e13dd))
- Add config endpoint - ([0a7da2d](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/0a7da2d46faeb07c9364e9634794d73018eaeee9))
- Add token/:id paths to auth - ([71e1c8f](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/71e1c8f4eb02009b5cb38ca9373e5454aab1e6e4))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update readme with auth info - ([b2e0b82](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/b2e0b828ede8964c52a7100bd280b7ccabb83c3e))
- *(docs)* Update changelog - ([6fba9d0](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/6fba9d0eb71734cacca44f59fbc4b8623aba245c))

### 🧪 Testing

- Add checks for auth in run endpoint - ([d492846](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/d4928462f174b1ccb22da7a2838edac2ac1a80b0))
## [2.1.4](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.1.3..v2.1.4) - 2026-10-23

### 🐛 Bug Fixes

- Pass server id through to actor - ([be80943](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/be809439639fd2b79b681de9a1d530bddf76a496))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update changelog - ([522fe46](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/522fe461d3db49620e114214cc5dc598c3927f43))
## [2.1.3](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.1.2..v2.1.3) - 2026-10-23

### 🐛 Bug Fixes

- Disable navbar overflow - ([3a125fb](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/3a125fbe7482a0071942478781d79b9f3f65412c))
- Make latest cards responsive - ([0a51d51](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/0a51d518511b475506fed16613f6fd8c6120d741))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update changelog - ([c2e15bf](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/c2e15bf92ade10b1d68872da1ba149922f9dada6))
- Update README.md - ([e14f975](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/e14f975f0b1efbdaeede13edb9013fa2e915a644))
- Update readme.md - ([8ba21a1](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/8ba21a10237f7bccc47c8c405973f122f7ae047c))
## [2.1.2](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.1.1..v2.1.2) - 2026-10-23

### 🐛 Bug Fixes

- Ready probes never firing - ([60faafc](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/60faafce8630d768a0b1084a9b58254c0cc656d3))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update changelog - ([f0f0bc0](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/f0f0bc0605e764253caace5f77710d63c2b7d0e3))
- Remove dangling package-lock.json - ([8e99fbc](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/8e99fbc4ca99870a79a8db6c5e186035debe5315))
## [2.1.1](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.1.0..v2.1.1) - 2026-10-23

### 🐛 Bug Fixes

- Issue with fallback 404s for direct to spa routes - ([176cc07](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/176cc07f40aa1b227bd882c6dd129866e9f91044))
- Order timeseries results - ([b6b0ff2](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/b6b0ff216ae3d31a49ec457aa8eea8490e71484d))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update changelog - ([5dedd95](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/5dedd9590757aad247eb6a5d919e68f0ff3bb26f))
## [2.1.0](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.0.3..v2.1.0) - 2026-10-23

### 🚀 Features

- Backend support for rate limiting speedtest runs - ([fa33818](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/fa33818f94be49095e3603226197695973073aec))
- Add page to show single result details - ([7e5801b](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/7e5801b5bfa86a06c11ebb769e2ca4a68b75c57c))

### 🐛 Bug Fixes

- Don't attempt a flood of requests when api is down - ([1c02622](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1c0262281724bc651adb76271e7cb64728371725))
- Incorrect gorm table - ([386aa74](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/386aa74dd4dc8a6ad172bf2efd40ae8663b389b3))
- Add ui support for 429s - ([88bda7c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/88bda7c255e378e56567e7465bceaa9c91a7fb65))
- Handle error-d values in results table - ([aad9ed2](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/aad9ed2c5085bec20082f6d2b89cb86cc5aee17e))

### ⚡ Performance

- Add index for timeseries query - ([8672434](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/86724348a85c6743a9e34c2f8a8b114dd0d89331))

### 📦 Dependencies

- *(deps)* Update module github.com/labstack/echo/v5 to v5.4.2 - ([8350704](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/8350704c7cb296f2140ca4b9981c33ccb9ddeace))
- *(deps)* Update module gorm.io/driver/postgres to v1.6.3 - ([6b07aa1](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/6b07aa1ab6290f053aa32bfd728fb93ae284c052))

### ⚙️ Miscellaneous Tasks

- *(docs)* Update changelog - ([2c6b3d5](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/2c6b3d5c8497040a28ef45fef70cc6a460ff3e6e))
- Add release scripts - ([270f8bc](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/270f8bc4fc99a12a12f6c26d1fd64863452cbaab))

### 🧪 Testing

- Add checks for limiter - ([a48206f](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/a48206fd389f8f7a22e00f3592fe812310def788))
## [2.0.3](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.0.2..v2.0.3) - 2026-10-22

### 🐛 Bug Fixes

- Add build version - ([2a78b46](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/2a78b46fd32d0c9a21156e7fe777a5688568a384))
- Add build version - ([a94abdd](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/a94abdd0e89d8f32e56deaf79df51a6fe8a7633a))
## [2.0.2](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.0.1..v2.0.2) - 2026-10-22

### 🐛 Bug Fixes

- Allow overridin francis hostname - ([5769e06](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/5769e06dec3ecac8411c894bc6b6af7d5377ed65))
## [2.0.1](https://github.com/henrywhitaker3/Speedtest-Tracker/compare/v2.0.0..v2.0.1) - 2026-10-22

### 🐛 Bug Fixes

- Api url path in dockefile - ([cf1c6c7](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/cf1c6c7a3f070f6954c5fe816fcbda3e3b8fb85c))
## [2.0.0] - 2026-10-22

### 🚀 Features

- Actor runs tests - ([ffdcaa6](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/ffdcaa62a6dbf29f6205ca763a39e4976374e390))
- Add cronjob to run tests on a schedule - ([1230c00](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1230c0051504d026fa1e80aaa7fcc2207d9dc502))
- Add handler to list records - ([6e1646e](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/6e1646e3bc772c77c980ce39e73af28967469f25))
- Add local docker-compose - ([ac14817](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/ac1481727fa8ce9f7a10ff4cef79826494e36b58))
- Add ui with button to trigger test - ([1a091a1](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1a091a1a9930dc5796c923b65f600f4ab5b069de))
- Add landing page with latest result - ([1fc9107](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1fc910762810a8211de7ad9075b7e5fc749cf0fb))
- Added latest results table - ([41c8f92](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/41c8f925d7c5e9dc65eca56bfff7574baa31edc5))
- Dynamic loading of data across components - ([3544233](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/3544233683ce64a018cbb777470ab62d773f3646))
- Add timeseries graphs - ([5717b5a](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/5717b5a8dab4476435dfb97b02f57345c9c678a3))
- Add ui into docker image - ([cbf0f7a](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/cbf0f7aa28522482c066ee44099247afe6fb9e6a))

### 🐛 Bug Fixes

- Move api endpoint path - ([33a778b](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/33a778b4b41a832bba0aea4eb6d44f5509553e1c))
- Add endpoint to get speedtest result - ([a38738f](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/a38738f93e33e97e902c359990f1b0dc98cf9c98))
- Add dockerfile - ([57e718e](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/57e718ed55fdb4b563c75cb13becf018ba0feb76))
- Use bytes in db - ([e0c303e](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/e0c303e226da14bd0cf8bd0cdc4ededeec08803d))
- Move to using raw bit per sec values instead of formatted - ([f34181b](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/f34181b6581ffcb13dc410a1806fddf9b4f164c1))
- Add metrics - ([ff816dd](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/ff816ddd7d5f5cd971e5242aa6b963d78e928484))
- Add mock graphs for stats - ([7a6ab6c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/7a6ab6c6f0b791ed89de8f77b2f4cec83804cace))
- Disable run button when test is inflight - ([06ae93a](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/06ae93a95c5a66056278d2e3667312923710f550))
- Import v2 package - ([84f2049](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/84f204958af172abbff4ca7a5a27d3b03c7707cf))

### 🚜 Refactor

- Move results to own package - ([6fd2fe3](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/6fd2fe3ecf93ab8c7ce35afc74b496eec2a80354))

### ⚙️ Miscellaneous Tasks

- Initial empty branch - ([7614b56](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/7614b5638b41374460f6bec19698d9f0e8988bcf))
- Add test workflow - ([def71ad](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/def71ad743d0880d8dcf4ed12d20ba16e63c18d6))
- Add gitignore - ([6eadae3](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/6eadae3973ceeedf29e66b24dd5fbbf7df115147))
- Remove leftover frontend things - ([26ce4cd](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/26ce4cd7c45712c674aa9245a15a53af9a0601ba))
- Add readme - ([dab9cb7](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/dab9cb7fde37770e5731d2226095a283b3b8cc5e))
- Add license - ([e319d5c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/e319d5cadeb0ed664c647b9acd89809908abeb27))
- Add build job - ([c405bed](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/c405bed51f27acb7f39b2719514a6f5fc4beb4ce))
- Add build job - ([05c2c8d](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/05c2c8d16ca285fad7e988ca2b8807314474abb2))
- Add build job - ([1dc634e](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/1dc634e75e7c642b116bd4a446453666685b961e))
- Add build job - ([90724db](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/90724dbeb4900c59accc223d464be012dc27fa54))

### 🧪 Testing

- Add results repo tests - ([2db1105](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/2db1105118e8d5e9f8d2abbf4be0af02313fb807))
- Add tests for listing - ([b82b51c](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/b82b51cfdc64af36cf6a78ea1dba35fdc0caf3ac))
- Split them out a bit - ([908f534](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/908f53458bc019692446c465a9de3cba542f1d01))
- Remove hist test - ([4284371](https://github.com/henrywhitaker3/Speedtest-Tracker/commit/42843712fc32a162691ad8ec46ef1ba514233292))
