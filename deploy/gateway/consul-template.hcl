# consul-template runs nginx as its child process: it renders the search upstream from the Consul
# catalog, starts nginx, and on every later change re-renders the file, logs the new membership and
# sends nginx SIGHUP, which reloads the configuration without dropping connections. The Consul
# address comes from CONSUL_HTTP_ADDR (consul:8500 in compose, the machine's own agent in the lab).

log_level = "info"

consul {
  retry {
    enabled     = true
    attempts    = 0
    backoff     = "250ms"
    max_backoff = "2s"
  }
}

template {
  source      = "/etc/consul-template/search_upstream.ctmpl"
  destination = "/etc/nginx/upstreams/search.conf"
  perms       = 0644

  exec {
    command = ["/usr/local/bin/log-membership"]
  }
}

exec {
  command       = ["nginx", "-g", "daemon off;"]
  reload_signal = "SIGHUP"
  kill_signal   = "SIGQUIT"
  kill_timeout  = "15s"
}
