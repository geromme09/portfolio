# Go Portfolio

A simple server-rendered portfolio built with Go templates and Tailwind via CDN.

## Run

```bash
go run .
```

Then open `http://localhost:8080`.

## Pages

- `/`
- `/projects`
- `/about`
- `/contact`

## Notes

- Project content is currently stored in Go structs in `main.go`.
- Tailwind is loaded through the CDN so you can style quickly without a frontend build step.
- This is a good starting point for later improvements like project detail pages, HTMX filtering, or moving content into JSON/Markdown.
