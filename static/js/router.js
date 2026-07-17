var Router = (function() {
    var routes = {};
    var currentRoute = null;

    function register(hash, handler) {
        routes[hash] = handler;
    }

    function navigate(hash) {
        window.location.hash = hash;
    }

    function start() {
        window.addEventListener('hashchange', handleRoute);
        handleRoute();
    }

    function handleRoute() {
        var hash = window.location.hash || '#/';
        var app = document.getElementById('app');

        // Parse route
        if (hash === '#/login') {
            if (API.isLoggedIn()) {
                navigate('#/');
                return;
            }
            Auth.renderLogin(app);
            updateNavbar(false);
            return;
        }

        if (hash === '#/register') {
            if (API.isLoggedIn()) {
                navigate('#/');
                return;
            }
            Auth.renderRegister(app);
            updateNavbar(false);
            return;
        }

        var shareMatch = hash.match(/^#\/share\/(.+)$/);
        if (shareMatch) {
            Share.renderView(app, shareMatch[1]);
            updateNavbar(false);
            return;
        }

        if (!API.isLoggedIn()) {
            navigate('#/login');
            return;
        }

        if (hash === '#/' || hash === '') {
            Dashboard.render(app);
            updateNavbar(true);
            return;
        }

        if (hash === '#/followed') {
            Followed.render(app);
            updateNavbar(true);
            return;
        }

        if (hash === '#/questions/new') {
            Question.renderCreate(app);
            updateNavbar(true);
            return;
        }

        var match = hash.match(/^#\/questions\/(\d+)$/);
        if (match) {
            Question.renderView(app, match[1]);
            updateNavbar(true);
            return;
        }

        // Unknown route
        navigate('#/');
    }

    function updateNavbar(loggedIn) {
        var nav = document.getElementById('navbar');
        if (loggedIn) {
            var user = API.getUser();
            var username = user ? user.username : '';
            nav.innerHTML =
                '<div class="nav-brand"><a href="#/">No Peek</a></div>' +
                '<div class="nav-links">' +
                    '<a href="#/">首页</a>' +
                    '<a href="#/followed">我的关注</a>' +
                    '<a href="#/questions/new">创建问题</a>' +
                    '<span>' + username + '</span>' +
                    '<button class="nav-form" onclick="Auth.logout()">登出</button>' +
                '</div>';
        } else {
            nav.innerHTML =
                '<div class="nav-brand"><a href="#/">No Peek</a></div>' +
                '<div class="nav-links">' +
                    '<a href="#/login">登录</a>' +
                    '<a href="#/register">注册</a>' +
                '</div>';
        }
    }

    return {
        register: register,
        navigate: navigate,
        start: start
    };
})();
