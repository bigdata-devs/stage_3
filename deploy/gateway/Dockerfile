# syntax=docker/dockerfile:1
# Search gateway (DECISIONS.md #18): nginx with consul-template as its supervisor. Build context is
# this folder: docker build -t boogle-engine/gateway deploy/gateway

FROM hashicorp/consul-template:0.43.1 AS consul-template

FROM nginx:1.28-alpine
COPY --from=consul-template /bin/consul-template /usr/local/bin/consul-template
COPY nginx.conf /etc/nginx/nginx.conf
COPY consul-template.hcl /etc/consul-template/config.hcl
COPY search_upstream.ctmpl /etc/consul-template/search_upstream.ctmpl
COPY --chmod=0755 log-membership.sh /usr/local/bin/log-membership
RUN mkdir -p /etc/nginx/upstreams
EXPOSE 7003 8081
ENTRYPOINT ["consul-template", "-config", "/etc/consul-template/config.hcl"]
