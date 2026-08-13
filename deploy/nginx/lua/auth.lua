-- CampusMart edge gateway authentication.
--
-- Responsibilities (and nothing else):
--   1. strip any client-supplied identity headers so they cannot be forged
--   2. IP allow/block filtering
--   3. verify the JWT signature and expiry (HS256)
--   4. inject X-User-Id / X-User-Name for the BFF
--
-- Authorization (roles, ownership, business rules) is the BFF's job, not ours.

local cjson = require "cjson.safe"
local jwt = require "resty.jwt"

local _M = {}

-- Paths reachable without a token. Matched as an exact path or as a prefix
-- followed by "/", mirroring the Java AuthFilter whitelist.
local WHITELIST = {
    "/app/login",
    "/app/register",
    "/app/goods/page",
    "/app/goods/search",
    "/app/goods/selectById",
    "/app/files",
    "/app/messages/list",
    "/app/messages/recent",
    "/app/payments/alipay/notify",
}

-- Prefixes that bypass auth entirely.
local OPEN_PREFIXES = { "/api/", "/ws", "/health", "/ping" }

local function split(str, sep)
    local out = {}
    if not str or str == "" then
        return out
    end
    for token in string.gmatch(str, "([^" .. sep .. "]+)") do
        token = token:gsub("^%s*(.-)%s*$", "%1")
        if token ~= "" then
            out[#out + 1] = token
        end
    end
    return out
end

local function ip_to_int(ip)
    local o1, o2, o3, o4 = ip:match("^(%d+)%.(%d+)%.(%d+)%.(%d+)$")
    if not o1 then
        return nil
    end
    return tonumber(o1) * 16777216 + tonumber(o2) * 65536 + tonumber(o3) * 256 + tonumber(o4)
end

-- ip_matches supports a bare address or CIDR notation.
local function ip_matches(ip, rule)
    if rule == ip then
        return true
    end
    local base, bits = rule:match("^(%d+%.%d+%.%d+%.%d+)/(%d+)$")
    if not base then
        return false
    end
    local ip_int, base_int, prefix = ip_to_int(ip), ip_to_int(base), tonumber(bits)
    if not ip_int or not base_int or not prefix or prefix < 0 or prefix > 32 then
        return false
    end
    if prefix == 0 then
        return true
    end
    local mask = (0xFFFFFFFF << (32 - prefix)) & 0xFFFFFFFF
    return (ip_int & mask) == (base_int & mask)
end

local function in_list(ip, list)
    for _, rule in ipairs(list) do
        if ip_matches(ip, rule) then
            return true
        end
    end
    return false
end

local function deny(status, message)
    ngx.status = status
    ngx.header["Content-Type"] = "application/json; charset=utf-8"
    ngx.say(cjson.encode({ code = status, message = message, data = nil }))
    return ngx.exit(status)
end

local function is_whitelisted(path)
    for _, prefix in ipairs(OPEN_PREFIXES) do
        if path == prefix or path:sub(1, #prefix) == prefix then
            return true
        end
    end
    for _, allowed in ipairs(WHITELIST) do
        if path == allowed or path:sub(1, #allowed + 1) == allowed .. "/" then
            return true
        end
    end
    return false
end

-- extract_token accepts "Authorization: Bearer <jwt>" or "access-token: <jwt>",
-- the two forms the existing clients send.
local function extract_token()
    local headers = ngx.req.get_headers()
    local authorization = headers["Authorization"]
    if authorization then
        local token = authorization:match("^[Bb]earer%s+(.+)$")
        if token then
            return token
        end
    end
    local access_token = headers["access-token"]
    if access_token and access_token ~= "" then
        return access_token
    end
    return nil
end

function _M.run()
    -- (1) Never trust an inbound identity header: the BFF treats these as
    -- authenticated, so they must only ever be set by us.
    ngx.req.clear_header("X-User-Id")
    ngx.req.clear_header("X-User-Name")

    -- (2) IP filtering.
    local client_ip = ngx.var.remote_addr
    local blocklist = split(os.getenv("GATEWAY_IP_BLOCKLIST"), ",")
    if #blocklist > 0 and in_list(client_ip, blocklist) then
        return deny(ngx.HTTP_FORBIDDEN, "ip blocked")
    end
    local allowlist = split(os.getenv("GATEWAY_IP_ALLOWLIST"), ",")
    if #allowlist > 0 and not in_list(client_ip, allowlist) then
        return deny(ngx.HTTP_FORBIDDEN, "ip not allowed")
    end

    -- (3) Whitelisted paths need no token.
    local path = ngx.var.uri
    if is_whitelisted(path) then
        return
    end

    local token = extract_token()
    if not token then
        return deny(ngx.HTTP_UNAUTHORIZED, "missing token")
    end

    local secret = os.getenv("JWT_SECRET")
    if not secret or secret == "" then
        ngx.log(ngx.ERR, "JWT_SECRET is not configured")
        return deny(ngx.HTTP_INTERNAL_SERVER_ERROR, "gateway misconfigured")
    end

    -- verify() checks the HS256 signature and the exp claim.
    local verified = jwt:verify(secret, token)
    if not verified.verified then
        ngx.log(ngx.WARN, "jwt verification failed: ", verified.reason or "unknown")
        return deny(ngx.HTTP_UNAUTHORIZED, "invalid token")
    end

    local payload = verified.payload or {}
    local user_id = payload.userId or payload.sub
    if not user_id then
        return deny(ngx.HTTP_UNAUTHORIZED, "token missing userId")
    end

    -- (4) Hand the identity to the BFF.
    ngx.req.set_header("X-User-Id", tostring(user_id))
    ngx.req.set_header("X-User-Name", tostring(payload.username or ""))
end

return _M
