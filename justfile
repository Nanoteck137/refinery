default:
    air

gen:
    go run ./cmd/internal gen

web:
    cd web && npm run dev -- --host

web-build:
    cd web && npm run build

web-check:
    cd web && npm run check

render-css:
    tailwindcss -i apis/render/css/style.css -o apis/render/static/style.css

lxc:
    nix build .#nixosConfigurations.refinery.config.system.build.tarball

test:
    go test ./apis/... ./app/... ./config/... ./database/... ./jobs/... ./service/... ./tasks/... ./tools/... ./types/... ./utils/...

test-build:
    nix build --no-link .#backend
    nix build --no-link .#web
    nix build --no-link .#docker

clean:
    rm -rf tmp
    rm -rf build
    rm -f result
