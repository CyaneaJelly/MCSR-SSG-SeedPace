//go:build zh

package main

import _ "embed"

// embeddedZhJSON 是中文版内置的种子中文译名（seed -> 中文名），
// 内容来自 seed_names_zh.json，编译时直接嵌入二进制。
// 编译中文版：go build -tags zh
//
//go:embed seed_names_zh.json
var embeddedZhJSON string
