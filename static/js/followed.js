var Followed = (function() {
    var countdownInterval = null;
    var scrollHandler = null;
    var currentPage = 1;
    var pageSize = 20;
    var totalQuestions = 0;
    var loadedQuestions = 0;
    var allQuestions = [];
    var isLoading = false;

    function render(container) {
        if (countdownInterval) {
            clearInterval(countdownInterval);
            countdownInterval = null;
        }
        if (scrollHandler) {
            window.removeEventListener('scroll', scrollHandler);
            scrollHandler = null;
        }

        currentPage = 1;
        allQuestions = [];
        loadedQuestions = 0;
        totalQuestions = 0;
        isLoading = false;

        container.innerHTML = '<div class="dashboard-header"><h1>我的关注</h1><a href="#/" class="btn">返回首页</a></div><div class="questions-list" id="followed-list"></div><div class="loading-more" id="loading-more" style="display:none">加载中...</div>';

        loadPage(container);
    }

    function loadPage(container) {
        if (isLoading) return;
        isLoading = true;

        var loadingEl = document.getElementById('loading-more');
        if (loadingEl) loadingEl.style.display = 'block';

        API.get('/api/v1/questions/followed?page=' + currentPage + '&pageSize=' + pageSize).then(function(data) {
            totalQuestions = data.total;
            var questions = data.questions || [];
            allQuestions = allQuestions.concat(questions);
            loadedQuestions = allQuestions.length;

            renderQuestions(container);

            isLoading = false;
            if (loadingEl) loadingEl.style.display = 'none';

            if (loadedQuestions < totalQuestions && !scrollHandler) {
                scrollHandler = function() {
                    if (isLoading) return;
                    var scrollPos = window.innerHeight + window.scrollY;
                    var docHeight = document.body.offsetHeight;
                    if (scrollPos >= docHeight - 200) {
                        currentPage++;
                        loadPage(container);
                    }
                };
                window.addEventListener('scroll', scrollHandler);
            }
        }).catch(function() {
            isLoading = false;
            if (loadingEl) loadingEl.innerHTML = '加载失败';
        });
    }

    function renderQuestions(container) {
        var list = document.getElementById('followed-list');
        if (!list) return;

        if (allQuestions.length === 0 && totalQuestions === 0) {
            list.innerHTML = '<div class="empty-state">还没有关注任何问题<br><br><a href="#/" class="btn">去首页看看</a></div>';
            return;
        }

        var html = '';
        for (var i = allQuestions.length - pageSize; i < allQuestions.length; i++) {
            if (i < 0) i = 0;
            if (i >= allQuestions.length) break;
            var q = allQuestions[i];
            if (q._rendered) continue;
            q._rendered = true;

            var badgeClass = q.status === 'revealed' ? 'badge-revealed' : 'badge-pending';
            var badgeText = q.status === 'revealed' ? '已揭晓' : '等待揭晓';

            html +=
                '<div class="question-card">' +
                    '<div class="question-header">' +
                        '<h3><a href="#/questions/' + q.id + '">' + escapeHtml(q.title) + '</a></h3>' +
                        '<span class="badge ' + badgeClass + '">' + badgeText + '</span>' +
                    '</div>' +
                    '<div class="question-author">提问者：' + escapeHtml(q.username) + '</div>' +
                    '<div class="question-preview">' + escapeHtml(truncate(q.content, 100)) + '</div>' +
                    '<div class="question-footer">' +
                        '<div class="question-meta">' +
                            '<span>创建于 ' + formatDate(q.created_at) + '</span>';

            if (q.status === 'pending') {
                html += '<span class="countdown" data-reveal-time="' + q.reveal_time + '"></span>';
            } else {
                html += '<span>揭晓于 ' + formatDate(q.revealed_at) + '</span>';
            }

            html += '</div>' +
                    '<button class="follow-btn following" data-id="' + q.id + '" onclick="Followed.unfollow(this, ' + q.id + ')">已关注</button>' +
                '</div></div>';
        }

        list.innerHTML += html;
        startCountdowns(container);
    }

    function unfollow(btn, questionId) {
        API.del('/api/v1/questions/' + questionId + '/follow').then(function() {
            btn.classList.remove('following');
            btn.textContent = '关注';
            setTimeout(function() {
                var card = btn.closest('.question-card');
                if (card) {
                    card.style.transition = 'opacity 0.3s';
                    card.style.opacity = '0';
                    setTimeout(function() {
                        card.remove();
                        for (var i = 0; i < allQuestions.length; i++) {
                            if (allQuestions[i].id === questionId) {
                                allQuestions.splice(i, 1);
                                break;
                            }
                        }
                        loadedQuestions = allQuestions.length;
                        if (allQuestions.length === 0) {
                            var list = document.getElementById('followed-list');
                            if (list) list.innerHTML = '<div class="empty-state">还没有关注任何问题<br><br><a href="#/" class="btn">去首页看看</a></div>';
                        }
                    }, 300);
                }
            }, 500);
        }).catch(function() {});
    }

    function startCountdowns(container) {
        var els = container.querySelectorAll('.countdown');
        if (els.length === 0) return;

        if (countdownInterval) clearInterval(countdownInterval);

        function update() {
            var now = Date.now();
            for (var i = 0; i < els.length; i++) {
                var el = els[i];
                var revealTime = new Date(el.getAttribute('data-reveal-time')).getTime();
                var diff = revealTime - now;

                if (diff <= 0) {
                    el.textContent = '揭晓时间已到，正在刷新...';
                    setTimeout(function() { render(container); }, 2000);
                    clearInterval(countdownInterval);
                    return;
                }

                var days = Math.floor(diff / (1000 * 60 * 60 * 24));
                var hours = Math.floor((diff % (1000 * 60 * 60 * 24)) / (1000 * 60 * 60));
                var minutes = Math.floor((diff % (1000 * 60 * 60)) / (1000 * 60));
                var seconds = Math.floor((diff % (1000 * 60)) / 1000);

                var text = '';
                if (days > 0) text += days + '天 ';
                if (hours > 0) text += hours + '小时 ';
                text += minutes + '分 ' + seconds + '秒';
                el.textContent = text;
            }
        }

        update();
        countdownInterval = setInterval(update, 1000);
    }

    function escapeHtml(str) {
        if (!str) return '';
        return str.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
    }

    function truncate(str, len) {
        if (!str) return '';
        return str.length > len ? str.substring(0, len) + '...' : str;
    }

    function formatDate(iso) {
        if (!iso) return '';
        var d = new Date(iso);
        return d.getFullYear() + '-' +
            String(d.getMonth() + 1).padStart(2, '0') + '-' +
            String(d.getDate()).padStart(2, '0') + ' ' +
            String(d.getHours()).padStart(2, '0') + ':' +
            String(d.getMinutes()).padStart(2, '0');
    }

    return {
        render: render,
        unfollow: unfollow
    };
})();
