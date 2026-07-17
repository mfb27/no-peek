var API = (function() {
    var BASE = '';

    function getToken() {
        return localStorage.getItem('token');
    }

    function setToken(token) {
        localStorage.setItem('token', token);
    }

    function clearToken() {
        localStorage.removeItem('token');
        localStorage.removeItem('user');
    }

    function getUser() {
        var u = localStorage.getItem('user');
        return u ? JSON.parse(u) : null;
    }

    function setUser(user) {
        localStorage.setItem('user', JSON.stringify(user));
    }

    function isLoggedIn() {
        return !!getToken();
    }

    function request(method, path, body) {
        var headers = { 'Content-Type': 'application/json' };
        var token = getToken();
        if (token) {
            headers['Authorization'] = 'Bearer ' + token;
        }

        var opts = { method: method, headers: headers };
        if (body !== undefined) {
            opts.body = JSON.stringify(body);
        }

        return fetch(BASE + path, opts).then(function(res) {
            if (res.status === 401) {
                clearToken();
                Router.navigate('#/login');
                throw new Error('unauthorized');
            }
            if (res.status === 204) {
                return null;
            }
            return res.json().then(function(data) {
                if (!res.ok) {
                    throw new Error(data.message || 'request failed');
                }
                return data.data;
            });
        });
    }

    function publicRequest(method, path) {
        var opts = { method: method, headers: {} };
        return fetch(BASE + path, opts).then(function(res) {
            if (res.status === 204) {
                return null;
            }
            return res.json().then(function(data) {
                if (!res.ok) {
                    throw new Error(data.message || 'request failed');
                }
                return data.data;
            });
        });
    }

    return {
        get: function(path) { return request('GET', path); },
        post: function(path, body) { return request('POST', path, body); },
        del: function(path) { return request('DELETE', path); },
        getPublic: function(path) { return publicRequest('GET', path); },
        getToken: getToken,
        setToken: setToken,
        clearToken: clearToken,
        getUser: getUser,
        setUser: setUser,
        isLoggedIn: isLoggedIn
    };
})();
