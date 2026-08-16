# go-blankdrop

从网页粘下来的文本常夹着一堆空行，看着脑仁疼。这个工具把空行清掉，还给你几种「留多少」的选择：

```bash
cat paste.txt | go-blankdrop                 # 空行全删
cat paste.txt | go-blankdrop -collapse       # 连续空行合并成一个，段落还在
cat paste.txt | go-blankdrop -keep 1         # 最多留 1 个连续空行
cat messy.txt | go-blankdrop -trim           # 只含空格的行也算空行，一起删
```

## 用法

```bash
go-blankdrop [选项] < 文本
  -trim        先去掉每行首尾空白再判断（"   " 也算空行）
  -collapse    连续空行合并成一个，而不是全删
  -keep 0      允许最多连续几个空行，0 表示全删
```

从标准输入读，结果打到标准输出。

## 三种模式的区别

- 默认 `-drop`：见空行就删，干净利落。
- `-collapse`：段落之间通常靠一个空行分隔，全删会把段落并到一起。合并成「最多一个」就能既清爽又保住结构。
- `-keep N`：比 collapse 更细，允许连续 N 个空行，比如 markdown 里想要两个空行隔开代码块就用 `-keep 1` 不行、用 `-keep 2`。

## 当库用

`Drop(lines, trim)`、`Collapse(lines, trim)`、`Keep(lines, trim, n)` 都返回新切片。
