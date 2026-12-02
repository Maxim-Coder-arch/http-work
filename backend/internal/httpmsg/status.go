package httpmsg

var statusText = map[int]string{
	200: "OK",
	400: "Bad Request",
	404: "Not Found",
	405: "Method Not Allowed",
	500: "Internal Server Error",
	501: "Not Implemented",
}

func StatusText(code int) string {
	if text, ok := statusText[code]; ok {
		return text
	}

	return "Unknown"
}
