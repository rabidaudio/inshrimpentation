
class ApiError extends Error {
    constructor(res, json) {
        super(`ApiError [${json.code}]: ${json.message}`)
        this.res = res
        this.code = json.code
    }
}

export async function get(path, queryOpts = {}) {
    const u = new URL(window.location.href)
    u.pathname = '/api' + path
    for (const [k, v] of Object.entries(queryOpts)) {
        if (v != null) {
            u.searchParams.set(k, v)
        }
    }
    const headers = new Headers()
    headers.set('Accept', 'application/json')
    const res = await fetch(u, { headers })
    const json = await res.json()
    if (res.status >= 400) {
        throw new ApiError(res, json)
    }
    return json
}
