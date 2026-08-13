# The -fat variant ships opm and the toolchain needed to install Lua modules.
FROM openresty/openresty:1.25.3.1-alpine-fat

# lua-resty-jwt provides the HS256 verification used by lua/auth.lua.
RUN opm get SkyLothar/lua-resty-jwt

COPY nginx.conf /usr/local/openresty/nginx/conf/nginx.conf
COPY lua/ /usr/local/openresty/nginx/lua/

EXPOSE 8080

CMD ["/usr/local/openresty/bin/openresty", "-g", "daemon off;"]
