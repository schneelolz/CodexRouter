# 管理接口契约

`openapi.json` 是 OpenAPI 3.0.3 规范，管理接口固定在 `/api/v1/`。推理正文不受此规范转换。

执行 `node scripts/generate-contract.mjs`，同时生成 Go DTO 和 TypeScript 类型；执行 `node scripts/generate-contract.mjs --check` 检查生成结果。生成器只支持本契约使用的必填对象、引用、数组、枚举及简单标量，遇到不支持的 schema 会失败，不会静默降级。

所有管理读取需要会话 cookie；写入还需要 `X-CSRF-Token`。一次性引导令牌只通过地址 fragment 交给页面，页面立即清除 fragment，再通过 `/auth/exchange` 交换。错误码为稳定机器标识，错误说明为用户可读文本。密钥字段标记 `writeOnly`，任何读取接口都不得返回密钥。
