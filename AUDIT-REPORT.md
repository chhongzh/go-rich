# go-rich / go-textualize 自查报告

## 总体结论

- **go-rich：按“100% 行为一致”的移植标准尚未达到 production-credible**。渲染主体完整、oracle 对拍覆盖面大，但存在真实终端尺寸不探测、Syntax 仅内置 23/602 词法器（未知语言/模板静默降级或规则错误）、Live 标准流重定向静默 no-op 等 major 缺口，以及多处“接受但无效果”的选项。
- **go-textualize：尚不具备 production-credible**。存在 critical 并发竞争（可触发 `fatal error: concurrent map writes`）与核心结构缺口（CommandPalette 从不显示、notifications/Notify 缺失、`@on` 选择器分发未接入、Linux 构建失败、生命周期时序与 Python 不一致）；高覆盖率测试未能发现这些问题。
- **Top 3 风险**
  1. go-textualize 跨泵数据竞争：reactive watchers、Widget refresh 标志、componentStyles map 均无同步，可致进程崩溃或状态丢失。
  2. go-textualize 核心功能结构性失效：CommandPalette 无法打开、`App.Notify` 不发送 Notify 消息、`@on` 选择器不生效，且 Linux 目标编译失败。
  3. go-rich 静默行为偏差：真实终端尺寸误报 80x25、语法高亮大面积降级/错误、Live 重定向无效，均破坏与 Python 的渲染一致性。
- **统计**：确认 86 条（含若干重复/重叠，报告中合并展示）、驳回 2 条、存疑 0 条。

## go-rich

### Critical（0）
无。

### Major（5 项，合并 2 组重复）

- **Console.Size 不查询真实终端尺寸** | console.go:908（另见 906-941、NewConsole 235-330） | 仅读 COLUMNS/LINES 并回落 80x25，Python 先用 `os.get_terminal_size` 探测标准流。证据：console.go:904-908 自注“未实现”，全仓无 TIOCGWINSZ/GetConsoleScreenBufferInfo 调用（win32_console.go:224 的 ScreenSize 只供 LegacyWindowsTerm）；oracle console.py:1012-1022。修复：实现 tty 探测并保留“显式 > dumb 80x25 > tty > COLUMNS/LINES > 80x25”优先级。
- **Syntax 仅内置 23/602 个 Pygments 词法器，未知语言静默降级纯文本** | syntax.go:29、1813-1821、3127-3129 | 19 个 regex lexer + json/text/rhtml 等；ruby/yaml/c/cpp 等返回 nil 并以 DefaultLexer 渲染。证据：syntax.go:22-32 自述；oracle Pygments 2.21 共 602 lexer，探针 yaml/c 整行无着色；Markdown 围栏代码块与 Traceback 也受影响。修复：补齐/生成常用 lexer 或以显式告警/错误暴露不支持。
- **RHTML 与 HTML+Django 复用 HTML 状态机，模板 token 错误** | syntax.go:1712-1726 | 注册名与别名存在但 `States: htmlSpec.States`。证据：oracle rhtml 在 offset 122 分歧（Python `<%=` 为注释色 149;144;119，Go `<` 为 error 色 237;0;126）；html+django `{{` 未着色；测试仅断言名称存在（syntax_markdown_test.go:4454-4455）。修复：移植 Erb/HtmlDjango 模板规则并补 oracle 渲染用例。
- **SyntaxGuessLexer 返回无法解析的别名，SyntaxFromPath 静默丢失高亮** | syntax.go:2415（2329-2331、2965-2975、3127-3133） | 猜测使用完整 Pygments 元数据，x.jinja→django、x.js→javascript+django、x.sql→tsql 等不在注册表，`Lexer()` 为 nil。证据：探针输出为纯文本（Python 有模板 token 颜色）；TestSyntaxGuessLexer 43/100 用例猜出未注册别名且只验证猜名。修复：注册常用模板/方言别名或显式处理，并加“猜测结果可解析”集成测试。
- **Live/Progress 的 redirect_stdout/redirect_stderr 为静默 no-op** | live.go:463（460-477） | 默认 true 且由 Progress 传入（progress.go:2038-2047），但 enableRedirectIO 仅记录字符串，不重定向标准流。证据：live.go:11-14 注释；FileProxy 已实现却无引用；Python live.py:77-80/198-201 替换 sys.stdout/stderr。修复：对 io.Writer 包 FileProxy，或公开文档化并提供 Go 原生 hook。

### Minor（24 项，合并重复）

- **Traceback 仅支持 ansi_dark/ansi_light 两种主题与 Python/Go 源码分词** | traceback.go:213（实测 218-229、2195-2204、2159-2166） | 其他主题名静默回落 ansi_dark，其余扩展名纯文本。证据：traceback.go:20-22 自述；oracle `Syntax.get_theme('monokai')` 可用而 Go 不支持。修复：复用 SyntaxGetTheme 主题表并扩展分词。
- **OnBrokenPipe 为桩、断管错误被吞且从不自动调用** | console.go:1922、2032-2035 | writeBuffer 丢弃 WriteString/Flush 错误，handler 只设 Quiet；无生产调用点。证据：grep 仅定义与 export_test.go:904；Python console.py:2024-2051 会 dup2 devnull 并 SystemExit(1)；Unix 上 Go 运行时默认 SIGPIPE 会退出，问题主要影响 Windows/非 std fd/Notify 场景。修复：检测 EPIPE 调用 handler 并暴露错误。
- **WithLogLocals 接受但无效果** | console.go:3748（字段 3706，原 3683 已过时） | 字段从不读取。证据：grep 仅声明/赋值；examples/log/main.go:56/99 也注明 no-op；Python console.py:1988-1995 渲染 render_scope。修复：移除/报错或接受用户传入 map。
- **Style.Render 无默认参数且 ColorSystem(0)=无颜色** | style.go:1035-1036、segment.go:460 | 必须显式传 3 参；Python 默认 TRUECOLOR，Go 零值即 ColorSystemNone；ApplyStyle 同样无默认。证据：console.go:58 定义 None=0，唯一内部调用以 Truecolor 传入；style.py:694-700、segment.py:174-179。修复：提供默认 helper/可选参数并文档说明 0 语义。
- **多处公共构造器/方法缺少 Python 默认参数** | table.go:596、columns.go:77、text.go:214、padding.go:97、align.go:68、layout.go:224、live.go:195、progress.go:2004、prompt.go:341/361/389/416、markup.go:242 | AddColumn(header)、NewColumns(nil)、NewPadding(renderable,pad)、RenderMarkup(markup,style,emoji,emojiVariant) 等均需显式传参。修复：提供便捷构造/variadic/零值默认。
- **包级 Print 无 file/flush 等价物** | rich.go:127（console.go:1459-1584） | PrintWith 无 file 选项（Python 的 flush 本就无效）。证据：rich/__init__.py:53-72 以 `Console(file=file)` 构造。修复：加 WithPrintFile/PrintTo。
- **progress.Open 缺 encoding/errors/newline 且返回字节 reader** | progress.go:2904（2458-2478、2770） | wrapFileOptions 无相关字段。证据：Python progress.py 转发 io.open 文本参数。修复：加选项与文本 reader 或明示二进制契约。
- **Jupyter 自动检测未实现** | console.go:451 | 仅 WithForceJupyter 赋值，NewConsole 不检测。证据：Python console.py:499-516/651 自动 `_is_jupyter()`。修复：尽力 env 探测并文档说明限制。
- **IsTerminal 把任意字符设备当终端** | console.go:785-791 | `*os.File` 以 ModeCharDevice!=0 判定，/dev/null 也返回 true。证据：Python console.py:963-968 用 file.isatty()；现无字符设备测试。修复：Windows GetConsoleMode / Unix ioctl。
- **WithReadBuffering 校验后被忽略** | progress.go:2790（2521-2528） | 末尾 `_ = buffering`，无缓冲实现。证据：grep 后续无引用；Python progress.py:1366 转发 buffering。修复：实现 bufio 包装或移除并注明。
- **OSC 8 超链接 ID 与 Python 不同** | style.go:576-597 | Go 用确定性 FNV-64，Python 用 24-bit 随机 counter+hash(meta)。证据：oracle id=7984323 vs Go 11241520189897825551；测试以正则归一化（syntax_markdown_test.go:29-35）。修复：文档化该不可达的字节级差异或提供可配置 ID 生成器。
- **SplitText 越界/零宽行为与 Python 不同且测试固化** | cells_test.go:386-404 | Go 返回整串，Python 抛 IndexError/ZeroDivisionError。证据：oracle 实测抛异常，测试注释承认。修复：返回 error/panic 对齐或重命名测试明确偏差。
- **AnsiDecoder.DecodeLine 少尾部 null span 且测试接受** | ansi_test.go:204（199-214） | Python 输出 (6,10,link) 与 (10,15,none)，Go 仅前者。证据：oracle；ansi.go:183-212 值类型无 null 标志。修复：保留等价 span 或文档说明。
- **Go map 渲染按 key 排序，丢失 dict 插入序** | json.go:12（395-427、484-486）、pretty.go:1110、1447 | Pretty/JSON/print_json 对 map 排序，NewJSONFromData(OrderedMap) 按 struct 字段输出而非 JSON 对象。证据：探针输出顺序与字段；json.go 无 OrderedMap 分支。修复：JSON 支持有序映射或明确文档化。
- **多测试无有效断言** | main_test.go:141-144、style_test.go:2153-2157、console_test.go:1966-1974、extras_test.go:1829-1831/1932-1934 | LoadIPythonExtension 仅“不 panic”、Style.Test 丢弃结果、仅验非 nil/非空。修复：断言具体输出或删除。
- **TestConsoleLegacyWindowsDetection 同义反复，Timer nil Output 分支未执行** | console_test.go:1987-2000、extras_test.go:2099-2103 | 只比对包装函数；注释称测 PrintElapsed(nil) 却未调用。修复：stub Win32 接口验证不变量并实际调用。
- **死代码残留** | traceback.go:1298-1301（原 1138 已漂移）、markdown.go:305/698/750、syntax.go:906 | dummy `_ = unicode.IsSpace` 块、mdTrimChars 无引用、mdParseLink* 仅测试调用、synUseStack 无引用。修复：删除并迁移测试专用包装。
- **生成代码无生成器且 header 非标准** | syntax.go:3515/5678、renderables_oracle_test.go:334、syntax_markdown_test.go:1525 | 生成块嵌在手写文件中部，不符合 `// Code generated ... DO NOT EDIT.` 首行规范，无 go:generate/生成脚本（tools 仅 gen_emoji.py、gen_unicode_data.py）。修复：提交可复现生成器并拆出首行规范声明。
- **Traceback golden 硬编码源码行号** | ui_test.go:879（877-907、928-937） | 行号变动即破坏无关测试；ref 缺失时 10 处静默 skip。修复：使用 testdata fixtures 并动态计算期望。
- **包级可变 hook 与导出 map/slice 无同步** | jupyter.go:152、logging.go:334、windows.go:14；color.go:115、emoji_codes.go:11、markdown.go:4008、ansi.go:71、highlighter.go:508 等 | hook 可并发重赋值，导出可变表（AST 扫描 31-33 个）可被调用方修改；内部缓存已加锁，属潜在竞态。证据：测试在 extras_test.go:735/1215、live_progress_test.go:3005 直接替换 hook。修复：加锁/原子或 setter，文档声明只读。
- **19 个 SCREAMING_SNAKE 导出标识符与全大写 var 违背 PascalCase** | box.go:437 等 11 个常量、default_styles.go:168、null_file.go:26、syntax.go:189/261-263、win32_console.go:28；themes.go:16 DEFAULT、emoji_codes.go:3624 EMOJI、spinners.go:18 SPINNERS | 部分存在双拼写（DEFAULT_STYLES=DefaultStyles）。修复：PascalCase 为主并将旧名标 deprecated。
- **导出声明缺 doc 注释** | protocol.go:10（15 个协议常量）、syntax.go、markdown.go、markup.go、screen.go、pretty.go:1541 等 | AST 现计 2120 导出/71 缺注释（原 37/2104 已漂移）；pretty.go:1435-1439 注释误挂 OrderedMapEntry。修复：补注释并修正误挂。
- **无根 README/LICENSE** | README.md（缺失） | 根目录仅 CLAUDE.md、PORTING.md；examples/README.md 链接 0 断链。修复：补根 README 与 LICENSE。
- **维护性超大文件** | markdown.go:1（4374 行）、syntax.go:7161、console.go:4296 | 相对上游 markdown.py 802 行约 5.4x、traceback 约 3.8x。修复：拆分生成块与元素表。
- **两个项目均无 git 仓库与 .gitignore** | .gitignore（缺失） | 仅 ref/rich、ref/textual 为 git 仓库；go-rich/ref 下有 2 个 __pycache__。修复：初始化 git 并添加 .gitignore。

### Info（2 项，合并 1 组重复）

- **若干 Python 模块级公共名字缺失/改名** | protocol.go:10、21；markup.go:209 | 无 NO_CHANGE/NoChange、WINDOWS、DEFAULT_JUSTIFY/DEFAULT_OVERFLOW；Go 为 JustifyDefault/OverflowFold/EscapeMarkup。修复：加薄别名或文档化替换名。
- **根包无 package doc 注释** | rich.go:1、3；pretty.go:1541 | `package rich` 后才有说明，`go doc .` 无概述；IsExpandable 无注释（原两条重复合并）。修复：Package 注释置于 clause 之前并补 IsExpandable 注释。

## go-textualize

### Critical（2）

- **CommandPalette 为 DOMNode 替身，命令面板从不显示** | command.go:2864（1773、2272、2366、2506-2573；app.go:7005-7013、7237-7242） | Python 为 SystemModalScreen 并 PushScreen；Go 走 pushCommandPalette 把非 Screen 的 palette 存入 a.commandPalette 并返回已完成 AwaitMount，面板永不挂载，默认 ctrl+p 失效。证据：CommandList/SearchIcon/CommandInput 均嵌 DOMNode；commandPalette 字段仅声明与赋值（app.go:794/7010）从不读取；探针前后 screen stack 恒为 1。修复：改嵌 SystemModalScreen 并 PushScreen，子类改真实基类，移除 no-op 回退。
- **ReactiveState.watchers 并发读写竞态** | reactive.go:1268（1254、921-937、326-331） | WatchReactive 读后 append 无锁，checkWatchers 同 map 无同步，多 widget OnMount 并发注册可触发 fatal map write。证据：20 widgets 探针 `go run -race` 报 14 races（1268 mapassign vs 1254 mapaccess）。修复：加 mutex 或串行到 owner pump，回调前快照。

### Major（19）

- **notifications 模块缺失，App.Notify 不发 Notify 消息** | app.go:7287（7300、7359；无 notifications.go） | 无 SeverityLevel/Notify/Notification/Notifications；直接 append 未导出 appNotification，OnNotify 不触发，Notifications() 返回 []any。证据：探针 OnNotify count=0、dynamic type *textual.appNotification；Python notifications.py:15-71、app.py:4679-4680。修复：移植 notifications.go，Notify 走消息路由，Toast 接收 Notification。
- **@on 选择器绑定从不参与消息分发** | message_pump.go:1190（on.go:21-22、341、394-399） | getDispatchMethods 仅按命名约定查找，从不调用 GetOnBindings/OnBinding.Matches；带选择器方法永不执行，命名 handler 无视选择器；注册表按 reflect code pointer 键控无法区分 receiver。证据：探针 #nomatch 命中 1（应 0）、#b 命中 0（应 1）；Python message_pump.py:743-799、_on.py:24-89。修复：接入 on registry、按 receiver+method 键控、抑制已装饰方法的命名分发。
- **扁平根包导致公共 widget 类改名** | widgets_sparkline.go:133、widgets_digits.go:41、widgets_progress_bar.go:170 | renderable 占用 Sparkline/Digits/Bar，widget 改 SparklineWidget/DigitsWidget/ProgressBarBar；另有 BaseDriver、DesignColorSystem、TimerEvent、LayoutMessage、ComposeWidgets 冲突。证据：Python widgets/__init__.py:59/85、_progress_bar.py:24；Go 无别名。修复：加别名或重命名遮蔽的包级变量（CLAUDE.md 要求 flat package）。
- **Widget refresh/layout 标志跨泵无同步** | widget.go:4902（4857-4890、4953-4977、字段 664-669） | refreshConfig/CheckRefresh 等读写普通字段，screen pump 与 widget pump 并发。证据：-race 探针 race（4881/4924、4859/4929）。修复：加锁或统一到 widget pump。
- **componentStyles map 跨泵读写竞态** | css_stylesheet.go:1922（1939；dom.go:2529/2539；widget.go:6911） | 屏幕泵 delete/写入 live map，widget 泵无锁读取/clear。证据：-race 探针 3 races（1922 mapdelete vs 2539 mapaccess、1939 vs 2539）。修复：加锁或 COW 发布快照。
- **cssTypes/CSSTypeNames 对嵌入基类使用 Go 结构体名** | dom.go:1667-1685、1705-1723 | 仅 chain[0] 应用 DOMCSSTypeName，嵌入基类用 domClassName。证据：探针 TimerWidget 得 [DOMNode DigitsWidget Timer Widget]、HasCSSTypeName("Digits")=false；Python _css_types 含 Digits。修复：对每个 chain 条目解析 CSS 名。
- **QueryOne/Query 类型选择器用 Go 类型名** | dom.go:2197-2214（2253、2282） | domSelectorTypeName 使用 domTypeName。证据：探针 QueryTypeOf[*DigitsWidget]() 返回 TimerWidget，QueryTypeOf[*TimerWidget]() 无匹配。修复：先解析为 DOMCSSTypeName。
- **App.OnMount 晚于 Screen.OnMount/ScreenResume** | app.go:8356（现 8371；4792/4799） | ScreenResume 先派发，App Mount 之后。证据：Go 探针 ScreenX.OnMount→ScreenResume→App.OnMount；Python oracle 为 child→App.on_mount→Screen→ScreenResume。修复：调整启动时序先派发 App Mount。
- **ListView/Header/Footer/RichLog/ProgressBar 子树延迟到 ScreenResume 后启动** | widgets_list_view.go:793-834（830） | widgetDeferSubtreeAfterScreenResume 以 CallAfterRefresh 启动，Screen.OnMount 时子项未挂载。证据：探针 Screen.OnMount items=3 mounted=0，ListItem OnMount 晚约 20ms；Python 全在 Screen.on_mount 前。修复：移除延迟或提前启动并纳入 AwaitMount。
- **初始 reactive watcher 时序不确定** | reactive.go:1062、1260-1266；dom.go:3610-3613 | 各 widget 泵 PostMount 并发初始化，初始回调乱序。证据：8 次探针 5 种顺序，Python 3/3 一致。修复：mount 阶段按树序同步初始化或串行化。
- **Selection.Extract 偏差被测试断言且 oracle 跳过** | render_core_selection_coverage_test.go:133（selection.go:150；render_core_oracle_test.go:276-279） | 负 Start.Y 时 Go 返回 ""，Python 返回 'ab'；oracle 跳过 13/180 IndexError 用例。修复：对齐行为或以 xfail 记录并补负偏移用例。
- **Grid Arrange 覆盖测试丢弃 27/30 结果** | coverage_app_test.go:6532（6511-6782） | 27 处仅 `if _, err := ...`，不校验 placements，另有 37 处忽略 Set 返回。修复：断言坐标/尺寸/span 等结果。
- **27 个 panic 期望检查过宽** | coverage_widgets_a_test.go:2569 等 7 文件（15 测试） | 仅断言发生任意 panic，nil 指针/越界也会通过；仅 coverage_css_widgets_h_test.go:168 比较 "boom"。修复：断言 panic 类型/消息。
- **多个覆盖测试只验证不报错（smoke）** | coverage_css_widgets_g_test.go:628；coverage_app_test.go:4823/5074；coverage_drivers_test.go:1367/736/1611；coverage_drivers2_test.go:271-280 等 | OptionList 丢弃渲染结果、PressKeys 不验投递、driver tick 不验 Escape、Win32EventMonitor 无断言。修复：断言可观察效果。
- **测试 helper 主动停 update timer 回避数据竞争** | widgets_lists_logs_test.go:162-195、widgets_markdown_test.go:44-70 | 注释自述 styles/render caches 并发不安全；74 处 wllPause、14 处 mdPause/mdClick，Pilot 测试不覆盖真实 timer 并发。证据：widgets_markdown.go:5501-5510 生产代码也停 timer；screen.go:2446-2490、strip.go:906-925 无锁（环境无 cgo，依据代码与注释）。修复：修缓存同步并加 -race 重叠测试。
- **Markdown 示例缺 example.md，相对链接失效** | examples/markdown/main.go:145-156 | demo.md:9 链接 ./example.md，临时目录只落地 demo.md，点击后 Load 失败进 handleException；examples/README.md:89-90 “仅文档用途”不实。修复：拷贝并随 embed 落地 example.md。
- **Merlin Timer CSS 变通仍必需（基类 CSS 类型名缺失）** | examples/merlin/main.go:97（88-98；dom.go:1705-1721、3477-3484） | 重复 Digits 的 height/box-sizing；删除后探针 Grid 行数为 0。修复：修 CSSTypeNames 后移除重复声明。
- **five_by_five startInitialGame 守卫仍必需** | examples/five_by_five/main.go:500（258-266） | 禁用 GameGrid.OnMount 并删除守卫后 5/5 次 Filled: 0；Screen.Mount 早于组合子节点。修复：保持变通并修复 Mount 顺序。
- **Linux 构建失败：syscall.TCFLSH 未定义** | drivers_linux.go:129 | `GOOS=linux GOARCH=amd64 go build ./...` 报 undefined: syscall.TCFLSH（windows/darwin 成功）。修复：本地常量 0x540B 并加 CI 跨平台构建。

### Minor（23）

- **LayoutMessage 的 handler_name 为 on_layout_message（应为 on_layout）** | messages.go:160、widgets_tab_pane.go:19 | 缺 HandlerName 覆盖；内部 handler 名为 OnLayoutMessage，移植的 OnLayout 永不触发。证据：运行时探针；Python message.py:62-86。修复：注册 HandlerName 并调整内部处理。
- **关键 API 签名丢失默认参数、option bag 无类型检查** | widgets_text_area.go:2285、widgets_tree.go:1168、widgets_button.go:413、app.go:7964/5030/4347/7300 等 | NewTextArea/NewTree/NewButton 等必须传参；Exit/PushScreen 无默认；NewButton/NewSelectChecked/NewDataTable 静默忽略未知 option。修复：variadic/typed options 并统一拒绝未知项。
- **App/DOMNode 公共方法缺失（含两处过时前提需修正）** | app.go:5570 等 | 无 Animator()、导出 driver hook、App.GetChildByType、DOMNode Tree/CSSTree；系统命令 provider 仅 NewSystemCommandsProviderFactory。注意 App.Batch(app.go:5598) 已等价 batch_update、ValidateTitle 可经 appCallOwner(app.go:1717/1728) 覆盖、go-rich 已有 Tree。修复：补导出包装。
- **suggestions.py / case.py 未移植** | ref/textual/src/textual/suggestions.py:7、case.py:5 | 无 GetSuggestion/GetSuggestions/CamelToSnake 导出，仅未导出 helper（color.go:1837、css_tokenizer.go:728、message.go:170）。修复：新增 suggestions.go/case.go 并复用。
- **根包 __all__ 缺口：全局 log、__version__、Widget/Screen .log** | app.go:2675 | 无包级 logger/版本常量/Widget.Log；标识符 Log 被 widget 占用。修复：提供 DefaultLog、版本常量与 Log() 转发并文档化命名取舍。
- **tree-sitter 支持为结构性桩** | tree_sitter.go:19、30；widgets_text_area.go:897-913 | PrepareQuery 恒 nil、QuerySyntaxTree 恒空、ReplaceRange 不更新树；默认环境无 tree_sitter 故默认行为一致。修复：引入绑定或明确文档禁用。
- **sameWatcherCallback 把不同 receiver 的绑定方法当重复** | reactive.go:1223（1255-1257） | 仅比较 Type+code pointer。证据：探针 w1.calls=1、w2.calls=0；Python 绑定方法比较含 __self__。修复：比较中加入 receiver 标识。
- **HandleException 在 a.mu 外写 returnCode/exception** | app.go:6137（2418、7974） | 与 ReturnCode/ExitWith 的加锁访问不一致，多个泵并发可竞态。修复：统一加锁。
- **滚动条经 App.StartWidget 绕过延迟启动门** | widget.go:4053（app.go:4333-4341、4141-4150） | 懒创建时立即 StartMessages，绕过 startupFinished/deferStartDepth 屏障（Python _start_widget 也立即启动，但 Go 自身屏障被绕过）。修复：走 scheduleStartWidgetMessages。
- **覆盖率测试以白盒为主** | coverage_app_test.go:305 | 68/69 测试文件为 package textual（仅 porting_fixes_ext_test.go 为外部包）；180/243 coverage/oracle 测试引用未导出函数，直接改内部状态。修复：补导出 API 行为测试并分开报告公共覆盖。
- **覆盖测试用真实 sleep 同步** | coverage_drivers2_test.go:279 等 | 12 处 time.Sleep、15 处 time.After、44 处 cvaWaitFor 5ms 轮询。修复：改用 channel/可控 timer。
- **覆盖测试存在恒真分支/仅 t.Log** | coverage_app_test.go:6286、6306、1781、5643；coverage_css_widgets_h_test.go:442 | evalActionLiteral 两侧都通过、actionParsePyInt("zz") 不可达、两处仅日志、decodeTreeJSON 错误被丢弃。修复：显式断言并移除无效用例。
- **包级 hook 手工保存/恢复且非 defer/t.Cleanup** | coverage_app_test.go:3302 等 | panic 时状态泄漏；全仓无 t.Parallel。修复：统一 t.Cleanup 恢复或改为可注入配置。
- **Oracle 测试将 ImportError/缺环境当 skip** | oracle_test.go:61/96/119/121、css_styles_test.go:46/64/95/98 | 无强制 CI 模式，绿测不保证 oracle 真跑；oracle 本身是真实 Python 子进程对拍（23/24 调 oracleCall/Run）。修复：加 required 开关并限定 skip 范围。
- **five_by_five 种子标签仍必需** | examples/five_by_five/main.go:200 | 去掉种子后探针 1/40 次缺 "Moves: 0"（原发现 3/40）；初始 watcher 先于 composed labels。修复：保持并修 reactive 初始化顺序。
- **examples/README 描述不精确** | examples/README.md:103、35-37、115-118 | “CSS 原样”与 merlin 例外矛盾、未提 theme_sandbox 额外一行、pause 时长描述不全。修复：更新文档。
- **code_browser 错误路径渲染无栈帧** | examples/code_browser/main.go:152 | 裸 PathError 不含帧，Python 渲染 frame box；仅坏文件/坏 UTF-8 触发。修复：携带堆栈 error 或文档说明。
- **根目录遗留大量构建/覆盖产物** | color_command.exe 等 | 3 个 exe 约 201.6MB、3 个 cover*.out 约 8.5MB、日志/隐藏 Python 脚本等（未初始化 git，“committed”表述不准确）。修复：删除并加 .gitignore。
- **Python 模块无对应 Go 文件/命名偏离** | app.go:7291（现 7300） | 缺 notifications.go/suggestions.go/case.go/css.go/layouts.go/widgets.go，document/* 并入 widgets_text_area.go，drivers_*_driver 与 renderables_blend_colors 命名不同，无 demo/。修复：补文件或在 PORTING.md 记录例外。
- **67 个导出可变 map/slice 全局变量** | css_constants.go:13/20、border.go:49、ansi_sequences.go:44、color_constants.go:11 | 任意调用方可修改。修复：不导出或提供只读访问。
- **77 个 init() 形成隐式注册顺序依赖** | layouts_factory.go:66（css_style_properties.go:1679） | 依赖文件名排序覆盖占位 factory；go-rich 另有 3 个 init（markdown.go:768/2304、traceback.go:2605 仅赋值）。修复：单点显式有序初始化。
- **维护性超大文件** | app.go:1（8662 行）、widget.go:7189、widgets_markdown.go:6241 等 | 远超上游（app.py 5040、_markdown.py 1723）；测试 coverage_app_test.go 6906、widget_test.go 6213（原 misc_test.go 实为 screen_test.go）。修复：按子系统拆分。
- **导出声明缺 doc 注释** | screen.go:933 等 | Screen 多个方法、app.go Write/Flush 等无注释（AST 现计 7630 导出/41 缺）。修复：补 Screen 等方法注释。

### Info（5）

- **3 个覆盖测试仅 Windows** | coverage_drivers2_test.go:1 | `//go:build windows` 共 3 测试/282 行，覆盖率数字依赖平台。修复：按 OS 分报并补跨平台测试。
- **Markdown parser 测试无 Python oracle** | coverage_widgets_b_test.go:17 | 42 测试/3652 行硬编码 token；oracle 仅覆盖 widgets 快照；抽查 blockquote 一致。修复：加 markdown-it-py oracle 对拍。
- **color_command 排序颜色名改变插入序** | examples/color_command/main.go:32；README:112-114 | map 无序故 sort，与 Python dict 顺序不同；核心仅导出无序 map。修复：核心导出有序切片。
- **审计期新增 Go-only helper 文件** | fields.go:1、panic_error.go | 无 Python 对应模块，偏离 1:1 映射且 PORTING.md 无说明。修复：文档记录。
- **大量 `...any` 与反射分发** | app.go:7291（现 7300） | go-textualize 201 处 ...any、62 文件 import reflect（go-rich 39/16，原 38/15）；属 CLAUDE.md 兼容性取舍。修复：补充 typed 替代并收敛反射。

## 驳回与存疑

### 驳回（2）
- **Binding/Theme 结构体字面量默认值与 Python dataclass 不符** | binding.go:129、theme.go:152 | 仅裸字面量场景成立，NewBinding/NewTheme 已处理默认值，示例/内部均走构造器（binding.go:202-211、theme.go:152-160、app.go:6471），无生产路径出错。非真实缺陷。
- **go vet 因 fields_test.go 重复 json tag 失败** | fields_test.go:39 | 不再复现：`go vet ./...` 两仓库均退出 0；fields_test.go:35-39 已改为不同 json tag（文件修改晚于审计重试）。

### 存疑（0）
无（CONFIRMED_AND_UNCERTAIN 中无 UNCERTAIN 条目）。

## 备注
- 本报告仅归纳给定已验证发现；部分 line 号按 verifyReason 更正（WithLogLocals 3683→3748、traceback.go 实测 218-229/2195-2204、app.go 8356→8371、App.Notify 7291→7300），且多处计数随并发修改有漂移（已注明）。
- 重复条目已合并：Console.Size ×2、语法词法器覆盖 ×2、OnBrokenPipe ×2、包级文档 ×2、模块映射与 suggestions/case 重叠。