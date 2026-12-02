package server

import (
	"fmt"
	"html"
)

func page(title, body string) []byte {
	return []byte(fmt.Sprintf(`<!DOCTYPE html>
<html lang="ru">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>%s</title>
<style>
:root {
  color-scheme: light dark;
  font-family: system-ui, "Segoe UI", Roboto, sans-serif;
}
* { box-sizing: border-box; }
body {
  margin: 0;
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 32px;
  background: #f6f5fb;
  color: #24202e;
}
.card {
  width: min(560px, 100%%);
  padding: 36px;
  border: 1px solid #e7e4f0;
  border-radius: 20px;
  background: #fff;
  box-shadow: 0 18px 40px -28px rgba(43, 24, 84, .45);
}
.eyebrow {
  margin: 0 0 12px;
  font-size: 13px;
  letter-spacing: .08em;
  text-transform: uppercase;
  color: #7b5bd6;
}
h1 {
  margin: 0 0 16px;
  font-size: 30px;
  line-height: 1.2;
  letter-spacing: -.02em;
}
p {
  margin: 0 0 20px;
  line-height: 1.55;
  color: #4b4557;
}
.message {
  padding: 16px 18px;
  border-radius: 12px;
  background: #f6f4fd;
  color: #2c2438;
  white-space: pre-wrap;
}
code {
  padding: 2px 6px;
  border-radius: 6px;
  background: #f2effa;
  font-family: ui-monospace, Consolas, monospace;
  font-size: .95em;
}
.button {
  display: inline-block;
  padding: 10px 18px;
  border-radius: 10px;
  background: #6c47d6;
  color: #fff;
  font-weight: 500;
  text-decoration: none;
}
@media (prefers-color-scheme: dark) {
  body { background: #14121a; color: #f0edf7; }
  .card { background: #1c1926; border-color: #2c2739; box-shadow: none; }
  p { color: #b3adc2; }
  .message { background: #242030; color: #ece7f6; }
  code { background: #2a2537; }
}
</style>
</head>
<body>
<main class="card">%s</main>
</body>
</html>`, html.EscapeString(title), body))
}
