#!/usr/bin/env fish

if test (count $argv) -ne 1
    echo "Usage: ./run.fish <sql>"
    exit 1
end

set sql $argv[1]

if not test -f "$sql"
    echo "Error: file '$sql' not found" >&2
    exit 1
end

docker exec -i postgres psql -v ON_ERROR_STOP=1 -U user -d searchive < "$sql"
