PKGS    := pkg/auth pkg/aws pkg/cloudflare pkg/coverage pkg/crypto pkg/dooray pkg/ga4 pkg/github pkg/gitlab pkg/grafana pkg/kafka pkg/slack pkg/sonarqube pkg/youtube
MODULES := $(PKGS)

build:
	@for m in $(MODULES); do echo "▶ build $$m" && (cd $$m && go build ./...) || exit 1; done

test:
	@for m in $(MODULES); do echo "▶ test $$m" && (cd $$m && go test ./...) || exit 1; done

tidy:
	go work sync
	@for m in $(MODULES); do echo "▶ tidy $$m" && (cd $$m && go mod tidy); done

vet:
	@for m in $(MODULES); do echo "▶ vet $$m" && (cd $$m && go vet ./...) || exit 1; done
