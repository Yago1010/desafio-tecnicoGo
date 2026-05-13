package docs

import (
	"bytes"
	"html/template"
	"net/http"
)

const swaggerHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
  <meta charset="UTF-8" />
  <title>Swagger — Desafio API</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
</head>
<body>
<div id="swagger-ui"></div>
<script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
<script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-standalone-preset.js"></script>
<script>
  window.onload = () => {
    window.ui = SwaggerUIBundle({
      url: "{{.SpecURL}}",
      dom_id: '#swagger-ui',
      presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
      layout: "StandaloneLayout"
    });
  };
</script>
</body>
</html>`

// SwaggerUI serves an HTML page loading Swagger UI from a CDN and pointing at openapiUrl (absolute path recommended).
func SwaggerUI(openapiURL string) http.HandlerFunc {
	tpl := template.Must(template.New("swagger").Parse(swaggerHTML))
	var buf bytes.Buffer
	_ = tpl.Execute(&buf, map[string]string{"SpecURL": openapiURL})
	body := buf.Bytes()
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body)
	}
}
