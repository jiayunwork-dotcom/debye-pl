# debye-pl

debye-pl 是一个等离子体德拜屏蔽核算工具：给定电子温度 Te（K）、电子数密度 ne（m⁻³）与离子价 Z，计算电子德拜长度 λD、电子等离子体角频率 ωp（及其循环频率 fp）和德拜球内粒子数 N_D，并按 N_D 是否 ≥1 给出「理想等离子体」判定；N_D < 1 时明确标出强耦合警告，不会把强耦合状态静默当作理想气体。

- 输入：JSON 参数（electron_temperature / density / ion_charge），示例见 `example/glow-1e16.json`（辉光放电数量级，λD 落在微米量级）；或给出一段密度范围做扫描
- 输出：λD（m 与 μm）、ωp（rad/s）、fp（Hz）、N_D、是否理想、耦合等级与说明；扫描还给出 λD–ne 曲线及 log-log 斜率
- 边界：Te ≤ 0、ne ≤ 0、离子价 < 1 均报错并返回 error JSON；空参数与超限 body 同样拒绝
- 依赖：纯标准库，无第三方模块

## 构建 / 测试

```text
go build ./...          # 编译（纯标准库）
go test ./...           # 单元测试（plasma / scan / server 三个包）
```

## 命令行

```text
go run . -calc example/glow-1e16.json   # 单点核算，打印 λD / fp / N_D
go run . -scan example/scan.json        # 密度扫描，打印采样数与 log-log 斜率
go run . -compare a.json b.json         # 对比两组参数，输出各量比值
go run . -check                         # 运行物理不变量自检（密度四倍、温度四倍规则）
go run . -http :8080                    # 启动 Web 界面：http://localhost:8080
```

`-calc` 的文件格式与 API 请求一致，例如：

```json
{"electron_temperature": 20000, "density": 1e16, "ion_charge": 1}
```

## Web 界面

`/` 提供静态页面。打开页面即自动加载 `example/glow-1e16.json`（经由 `GET /api/example`），点「计算」调用 `POST /api/debye` 显示核算结果；点「密度扫描」调用 `POST /api/scan`，扫描折线完全来自接口返回的采样点（默认 2^11 个采样，对数轴下斜率为 -0.5），页面不内置任何曲线数据。

API：

- `POST /api/debye`：`{"electron_temperature":20000,"density":1e16,"ion_charge":1}` → λD、ωp、N_D、是否理想
- `POST /api/scan`：`{"density_start":1e14,"density_end":1e19,"samples":1024,"electron_temperature":20000}` → 曲线与统计
- `GET /api/example`：返回内置辉光算例
- 非法输入一律返回 `{"error": "..."}` 错误体（4xx），不会以空表 200 应答

字段命名统一采用下划线命名。单位说明：Te 用开尔文、ne 用每立方米粒子数、长度输出为米并附带微米换算。
