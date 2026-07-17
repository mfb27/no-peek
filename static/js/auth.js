var Auth = (function() {
    function renderLogin(container) {
        container.innerHTML =
            '<div class="auth-container">' +
                '<h1>登录</h1>' +
                '<div id="auth-error" class="error" style="display:none"></div>' +
                '<form id="login-form">' +
                    '<div class="form-group">' +
                        '<label for="username">用户名</label>' +
                        '<input type="text" id="username" name="username" required>' +
                    '</div>' +
                    '<div class="form-group">' +
                        '<label for="password">密码</label>' +
                        '<input type="password" id="password" name="password" required>' +
                    '</div>' +
                    '<button type="submit" class="btn" style="width:100%">登录</button>' +
                '</form>' +
                '<div class="auth-link">' +
                    '没有账号？<a href="#/register">注册</a>' +
                '</div>' +
            '</div>';

        document.getElementById('login-form').addEventListener('submit', function(e) {
            e.preventDefault();
            var username = document.getElementById('username').value;
            var password = document.getElementById('password').value;
            var errDiv = document.getElementById('auth-error');
            errDiv.style.display = 'none';

            API.post('/api/auth/login', { username: username, password: password })
                .then(function(data) {
                    API.setToken(data.token);
                    API.setUser(data.user);
                    Router.navigate('#/');
                })
                .catch(function(err) {
                    errDiv.textContent = err.message || '登录失败';
                    errDiv.style.display = 'block';
                });
        });
    }

    function renderRegister(container) {
        container.innerHTML =
            '<div class="auth-container">' +
                '<h1>注册</h1>' +
                '<div id="auth-error" class="error" style="display:none"></div>' +
                '<form id="register-form">' +
                    '<div class="form-group">' +
                        '<label for="username">用户名</label>' +
                        '<input type="text" id="username" name="username" required>' +
                    '</div>' +
                    '<div class="form-group">' +
                        '<label for="email">邮箱</label>' +
                        '<input type="email" id="email" name="email" required>' +
                    '</div>' +
                    '<div class="form-group">' +
                        '<label for="password">密码</label>' +
                        '<input type="password" id="password" name="password" required minlength="8">' +
                    '</div>' +
                    '<div class="form-group">' +
                        '<label for="confirm_password">确认密码</label>' +
                        '<input type="password" id="confirm_password" name="confirm_password" required minlength="8">' +
                    '</div>' +
                    '<button type="submit" class="btn" style="width:100%">注册</button>' +
                '</form>' +
                '<div class="auth-link">' +
                    '已有账号？<a href="#/login">登录</a>' +
                '</div>' +
            '</div>';

        document.getElementById('register-form').addEventListener('submit', function(e) {
            e.preventDefault();
            var username = document.getElementById('username').value;
            var email = document.getElementById('email').value;
            var password = document.getElementById('password').value;
            var confirmPassword = document.getElementById('confirm_password').value;
            var errDiv = document.getElementById('auth-error');
            errDiv.style.display = 'none';

            if (password !== confirmPassword) {
                errDiv.textContent = '两次输入的密码不一致';
                errDiv.style.display = 'block';
                return;
            }

            API.post('/api/auth/register', { username: username, email: email, password: password })
                .then(function(data) {
                    API.setToken(data.token);
                    API.setUser(data.user);
                    Router.navigate('#/');
                })
                .catch(function(err) {
                    errDiv.textContent = err.message || '注册失败';
                    errDiv.style.display = 'block';
                });
        });
    }

    function logout() {
        API.post('/api/auth/logout', {}).then(function() {
            API.clearToken();
            Router.navigate('#/login');
        }).catch(function() {
            API.clearToken();
            Router.navigate('#/login');
        });
    }

    return {
        renderLogin: renderLogin,
        renderRegister: renderRegister,
        logout: logout
    };
})();
