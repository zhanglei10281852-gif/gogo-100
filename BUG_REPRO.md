# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

带引号的 csv 一到含逗号的行就多出一列。cut -d , -H -f 3 examples/shipments.csv 取 note 列，输出变成 holds 120 units，后半句 split across two pallets 不见了；最后一行的 trailing comma 后面那个逗号也没了；只有不含逗号的两行是完整的。stats -d , -H -n 3 examples/shipments.csv 报 records 4、widest record 4、ragged true，可这个文件表头只有三列，每一行也只写了三个字段。制表符分隔的 examples/shipments.tsv 完全正常，csv 里不含逗号的行也正常，只有引号里含分隔符的那些行会被切开，多出来的那一段变成了新的一列，于是第三列往后的选择整体错位。字段里含分隔符本来就是引号存在的理由，我们的导出流程一直靠这一点。先不要修改代码。请调查为什么引号内部的分隔符会把字段切开，给出可核验证据、完整因果链，并定位具体 Go 文件和符号。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gogo-100
- 仓库地址：https://github.com/zhanglei10281852-gif/gogo-100.git
- parent SHA：f56f4f90157221bb97d7c5e5835e195ffaa32ea3

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gogo-100.git bug-repro
cd bug-repro
git checkout --detach f56f4f90157221bb97d7c5e5835e195ffaa32ea3
go test ./internal/record -run "^TestSplitKeepsADelimiterInsideAQuotedField$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/record -run "^TestSplitKeepsADelimiterInsideAQuotedField$" -count=1 -v
=== RUN   TestSplitKeepsADelimiterInsideAQuotedField
    quoted_delimiter_test.go:19: Split = [alpha north holds 120 units  split across two pallets] (4 fields), want [alpha north holds 120 units, split across two pallets] (3 fields)
--- FAIL: TestSplitKeepsADelimiterInsideAQuotedField (0.00s)
FAIL
FAIL	Cutlass/internal/record	0.002s
FAIL

```

stderr：

```text
warning: internal/record/quoted_delimiter_test.go has type 100755, expected 100644
warning: internal/record/quoted_delimiter_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/record -run "^TestSplitKeepsADelimiterInsideAQuotedField$" -count=1 -v
=== RUN   TestSplitKeepsADelimiterInsideAQuotedField
    quoted_delimiter_test.go:19: Split = [alpha north holds 120 units  split across two pallets] (4 fields), want [alpha north holds 120 units, split across two pallets] (3 fields)
--- FAIL: TestSplitKeepsADelimiterInsideAQuotedField (0.01s)
FAIL
FAIL	Cutlass/internal/record	0.151s
FAIL

```

stderr：

```text
warning: internal/record/quoted_delimiter_test.go has type 100755, expected 100644
warning: internal/record/quoted_delimiter_test.go has type 100755, expected 100644

```

## 通过条件

定位 internal/record/record.go 的 Split 中按分隔符切分的那个 case，说明它丢掉了对 inQuotes 的守卫；解释 inQuotes 仍然被引号分支翻转、成对引号仍然折叠成字面引号、行尾仍然用它判断未闭合的引号，但这个状态已经不再参与分割判断，因此引号内的分隔符与引号外的分隔符被同等对待；说明由此产生的连锁后果：Read 把 Split 的结果直接当作一条记录的字段，于是这些行的字段数比表头多一个，Table.Width 变成 4、Table.Ragged 变成 true，cut -d , -H -f 3 取到的只是被截断的前半段且后续列整体错位，stats -d , -H -n 3 报出 records 4 与 widest record 4 与 ragged true；说明为什么制表符分隔的输入以及 csv 里不含逗号的行都不受影响，只含引号不含分隔符的行也不受影响；说明正确行为是只有在 inQuotes 为假时分隔符才结束一个字段；有可核验证据且目标仓库零改动；本题的校准与远端复跑均在 golang:1.22 linux/amd64 单架构完成，结论可用同一环境复核。
