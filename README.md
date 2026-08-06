# go-csv

CSV 小工具：看行列统计、对数值列求和/均值、按列筛选。

先准备一个示例文件 `sample.csv`：

```csv
name,score,class
Alice,90,A
Bob,75,B
Cara,88,A
```

然后：

```powershell
go run . stats sample.csv
go run . sum sample.csv -col score
go run . mean sample.csv -col score
go run . max sample.csv -col score
go run . min sample.csv -col score
go run . filter sample.csv -col class -val A
go run . sort sample.csv -col score        # 按分数升序
go run . sort sample.csv -col score -desc  # 降序
```

`-col` 可以填列名（如 `score`），也可以填 1 起的列号（如 `2`）。

子命令：

| 命令 | 说明 |
|------|------|
| `stats <文件>` | 行数、列数、每列是数值/文本/混合 |
| `sum <文件> -col <列>` | 数值列求和 |
| `mean <文件> -col <列>` | 数值列求均值 |
| `max <文件> -col <列>` | 数值列最大值 |
| `min <文件> -col <列>` | 数值列最小值 |
| `filter <文件> -col <列> -val <值>` | 按某列等于某值筛选行 |
| `sort <文件> -col <列> [-desc]` | 按某列排序（数值按大小，文本按字典序） |

实现上几个点：

- `FieldsPerRecord` 设为 -1，容忍某些行少几列的导出文件。
- 列索引同时支持「列名」和「列号」，内部统一转成下标。
- 非数值单元格在 sum/mean/max/min 时会被自动跳过，不会让整列算崩。
- `sort` 会先看该列是否整体为数值，是就按大小排，否则按字典序，`-desc` 反转。

临时处理 Excel 导出的 csv 时挺省事，不用为此开个 Python 环境。
