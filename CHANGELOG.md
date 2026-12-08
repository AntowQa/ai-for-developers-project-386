# Changelog

## [1.3.0](https://github.com/AntowQa/ai-for-developers-project-386/compare/v1.2.0...v1.3.0) (2026-12-08)


### Features

* **deploy:** автономный Docker-образ и демо на Render ([#22](https://github.com/AntowQa/ai-for-developers-project-386/issues/22)) ([7681db7](https://github.com/AntowQa/ai-for-developers-project-386/commit/7681db7737d81bbd7ed4b01264b8bc7e0f107ba9))
* **deploy:** собрать автономный Docker-образ для Render ([#22](https://github.com/AntowQa/ai-for-developers-project-386/issues/22)) ([7b533b5](https://github.com/AntowQa/ai-for-developers-project-386/commit/7b533b52d833dfbb88145d3925d2c84699ca2af8))


### Bug Fixes

* **deploy:** сохранить прямые ссылки и стабилизировать проверку записи ([#22](https://github.com/AntowQa/ai-for-developers-project-386/issues/22)) ([a849873](https://github.com/AntowQa/ai-for-developers-project-386/commit/a8498731e339bc91740366033b7ecc45fe042501))
* **deploy:** указать OAuth-клиент в секции Codex MCP ([#22](https://github.com/AntowQa/ai-for-developers-project-386/issues/22)) ([2096a57](https://github.com/AntowQa/ai-for-developers-project-386/commit/2096a57e02095cd2729dbc24262faa941b8e44bf))

## [1.2.0](https://github.com/AntowQa/ai-for-developers-project-386/compare/v1.1.0...v1.2.0) (2026-12-08)


### Features

* **booking:** accept owner-defined event type IDs and handle slot conflicts ([31bf6f9](https://github.com/AntowQa/ai-for-developers-project-386/commit/31bf6f944eb07d340f49ec0fc74e73d57cd8ba2c))
* **booking:** дать владельцу задавать ID типа встречи и возвращать 409 при пересечении записей ([e92405f](https://github.com/AntowQa/ai-for-developers-project-386/commit/e92405f20abced532fe0057bc3c292fc477416a0))
* **web:** generate meeting UUIDs and simplify meeting labels ([#11](https://github.com/AntowQa/ai-for-developers-project-386/issues/11)) ([2d6b442](https://github.com/AntowQa/ai-for-developers-project-386/commit/2d6b442b1e73d9dcb3f7f5d7a605f0884747eb05))


### Bug Fixes

* **contract:** generate Go routes and verify all artifacts ([#10](https://github.com/AntowQa/ai-for-developers-project-386/issues/10), [#13](https://github.com/AntowQa/ai-for-developers-project-386/issues/13)) ([0517f09](https://github.com/AntowQa/ai-for-developers-project-386/commit/0517f0965d877b3d3ed9a1528e7347d750fa5d42))
* **contract:** генерировать маршруты Go и проверять все артефакты ([#10](https://github.com/AntowQa/ai-for-developers-project-386/issues/10), [#13](https://github.com/AntowQa/ai-for-developers-project-386/issues/13)) ([d7281c7](https://github.com/AntowQa/ai-for-developers-project-386/commit/d7281c7d7d9829eb48e2e02c77414e6d1d6d5290))
* **contract:** описать нормализацию email гостя ([#13](https://github.com/AntowQa/ai-for-developers-project-386/issues/13)) ([d3e27b5](https://github.com/AntowQa/ai-for-developers-project-386/commit/d3e27b56b3796c2cedbbe83c941c5f83f5da9a97))

## [1.1.0](https://github.com/AntowQa/ai-for-developers-project-386/compare/v1.0.0...v1.1.0) (2026-12-08)


### Features

* **web:** clarify the booking steps and adapt the interface for mobile ([295f147](https://github.com/AntowQa/ai-for-developers-project-386/commit/295f147863e1f592e088c48864032ac5338cf552))

## 1.0.0 (2026-12-08)


### Features

* add the application skeleton ([d44f27b](https://github.com/AntowQa/ai-for-developers-project-386/commit/d44f27bc24f6043d61d97db2c17a1cdc171403bf))
* add the application skeleton ([44694e3](https://github.com/AntowQa/ai-for-developers-project-386/commit/44694e373e992cdced1598893bf11880c74d1a45))
* **booking:** confirm a slot and recover from conflicts ([75602ab](https://github.com/AntowQa/ai-for-developers-project-386/commit/75602ab42c14fe9f3942e1ddd7c6a5546cf8f873))
* **booking:** integrate owner event catalog ([27d38cb](https://github.com/AntowQa/ai-for-developers-project-386/commit/27d38cba530d364aed82b373f3650a7f5bf8ee42))
* **booking:** let the owner create event types ([056cce4](https://github.com/AntowQa/ai-for-developers-project-386/commit/056cce4ce25472c33b5d88fd12d7e8339ab0f36e))
* **booking:** reserve guest slots atomically ([fea4083](https://github.com/AntowQa/ai-for-developers-project-386/commit/fea4083340fa98b8dfe4076353f22ed4508dc429))
* **booking:** show available Moscow calendar slots ([85c78cf](https://github.com/AntowQa/ai-for-developers-project-386/commit/85c78cf5cd49e10c8da9c6c2d52110e88afc7e79))
* **booking:** show the owner's event catalog ([20020a1](https://github.com/AntowQa/ai-for-developers-project-386/commit/20020a1465ebd9db1cedd75c32c28b1f0071ee64))
* **booking:** show upcoming meetings to the owner ([0665b51](https://github.com/AntowQa/ai-for-developers-project-386/commit/0665b5125bf280990282218e54157b17466e267a))
* **web:** add home and booking entry pages ([ab1297c](https://github.com/AntowQa/ai-for-developers-project-386/commit/ab1297cbb7d7ad371ce799f3ce3939d5ae9cc563))
* запись на звонок и календарь владельца ([336e559](https://github.com/AntowQa/ai-for-developers-project-386/commit/336e559d3069e2c9dca6bb3056d7887757af54c4))


### Bug Fixes

* **api:** use TypeSpec and smoke-test the running server ([23470b8](https://github.com/AntowQa/ai-for-developers-project-386/commit/23470b83d4671591c2645a973f6d03d691f53a0f))
* **booking:** enforce slot precision and JSON error contracts ([59595e0](https://github.com/AntowQa/ai-for-developers-project-386/commit/59595e010e6bc1943c7750657e42ed9129fd4019))
* **calendar:** refresh availability when slots expire ([6610539](https://github.com/AntowQa/ai-for-developers-project-386/commit/6610539aa8895c0f8e73d5c12f080761e941ecea))
