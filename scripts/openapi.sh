#!/bin/sh
set -eu

mode=${1:-generate}
case "$mode" in
  generate|check) ;;
  *) echo "Использование: $0 [generate|check]" >&2; exit 2 ;;
esac
output=$(mktemp -d)
trap 'rm -rf "$output"' EXIT HUP INT TERM

swag init \
  --v3.1 --generalInfo doc.go \
  --dir internal/adapters/httpapi,internal/app/auth,internal/app/budget,internal/app/importer,internal/domain/push,internal/adapters/httpserver,internal/domain/statement,internal/domain/finance,internal/app/goals \
  --parseInternal --requiredByDefault --outputTypes yaml \
  --output "$output"
# Swaggo выводит маркер x-nullable. В OpenAPI 3.1 нужен union типов JSON Schema.
{
  echo '# Чтобы обновить этот файл, запустите make swagger.'
  awk '
    previous == "        plan:" && /^          \$ref: .*\/budget[.]Plan/ {
      print previous
      print "          oneOf:"
      print "            - " substr($0, 11)
      previous = "            - type: \"null\""
      next
    }
    /^[[:space:]]+x-nullable: true$/ {
      match($0, /^[[:space:]]+/)
      indent = substr($0, 1, RLENGTH)
      if (previous != indent "type: string") {
        print "Ожидался тип string перед x-nullable" > "/dev/stderr"
        failed = 1
        exit 1
      }
      print indent "type: [string, \"null\"]"
      previous = ""
      next
    }
    {
      if (NR > 1 && previous != "") print previous
      previous = $0
    }
    END {
      if (!failed && previous != "") print previous
    }
  ' "$output/swagger.yaml"
} > "$output/openapi.yaml"

if [ "$mode" = check ]; then
  diff -u ../api/openapi.yaml "$output/openapi.yaml" || {
    echo 'OpenAPI устарел. Запустите make swagger.' >&2
    exit 1
  }
  diff -u internal/adapters/swagger/openapi.yaml "$output/openapi.yaml" || {
    echo 'Встроенный OpenAPI устарел. Запустите make swagger.' >&2
    exit 1
  }
else
  cp "$output/openapi.yaml" ../api/openapi.yaml
  cp "$output/openapi.yaml" internal/adapters/swagger/openapi.yaml
fi
