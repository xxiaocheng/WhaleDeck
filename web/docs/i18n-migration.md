### 目标
- 引入 vue-i18n 实现中英文双语，默认中文；支持切换并持久化
- Element Plus 内置文案随语言切换；路由标题国际化；表单与消息国际化
- 文案资源模块化，可扩展 ICU；按语言懒加载分包

### 结构
- `src/plugins/i18n.ts`: i18n 实例，locale 从 localStorage 或浏览器推断；`globalInjection: true`
- `src/utils/i18n.ts`: 便捷函数 `t`、`setLang`、`getLang`；动态加载语言包
- `src/locales/{zh-CN,en-US}/index.ts`: 语言资源，命名空间：`nav/common/form/container/...`
- `vite.config.js`: 集成 `@intlify/unplugin-vue-i18n`，include `src/locales/**`

### 集成
- 在 `src/main.js` 中 `app.use(i18n)`；根据当前语言注入 Element Plus locale
- 在 `src/App.vue` 顶部增加语言切换 `ElSelect`；切换后调用 `setLang` 并临时强制刷新确保 Element Plus 内置文案切换（可用 ConfigProvider 持续优化为无刷新切换）。
- 路由 `meta.titleKey` + `afterEach` 设置 `document.title = t(meta.titleKey)+' - '+t('nav.appName')`

### 文案约定
- 命名空间示例：
  - `common`: ok/cancel/save/delete/confirm/actions/search/reset
  - `nav`: dashboard/containers/images/volumes/networks/settings/appName/logout/login
  - `form`: required/invalid/submitSuccess/submitFailed
  - `container`: create/delete/restart/start/stop/stats/cpu/memory/network/logs/terminal/details
  - `image`, `network`, `volume`, `project`, `dashboard`, `error`
- 支持 ICU 插值：`helloUser: '你好，{name}！你有 {count} 条消息'`

### 懒加载
- `setLang` 内使用 `import('@/locales/${lang}/index.ts')` 动态导入；首次启动在 `main.js` 预加载当前语言包

### 扫描脚本
- `npm run i18n:scan` 执行 `scripts/i18n-scan.cjs`，扫描 `src/**/*.{vue,js,ts}` 中未国际化中文，输出 `i18n-report.json`

### 渐进迁移
- 本次替换覆盖侧边导航、Dashboard 大部分可见文案与部分弹窗，其他页面仍含中文硬编码，已待办标识 TODO(i18n)。建议在后续 PR 中逐步替换并补充语言 key。

### 常见陷阱
- Element Plus 的 locale 需要通过 `<el-config-provider :locale="...">` 或 `app.use(ElementPlus, { locale })` 注入；若动态切换不刷新，请将 `App.vue` 顶层包裹 `ElConfigProvider` 并用响应式 locale。
- 校验提示需替换为 `$t('form.required')` 等；目前部分校验规则仍使用中文消息，后续统一。

### 验证
- 默认中文；切换英文；刷新后语言保持
- Element Plus 组件按钮/空状态等随语言变化（当前通过刷新保证）
- 路由标题随语言变化


