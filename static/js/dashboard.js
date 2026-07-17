var Dashboard = (function() {
    var countdownInterval = null;
    var scrollHandler = null;
    var currentPage = 1;
    var pageSize = 20;
    var totalQuestions = 0;
    var loadedQuestions = 0;
    var allQuestions = [];
    var isLoading = false;
    var isRendering = false;

    function render(container) {
        if (isRendering) return;
        isRendering = true;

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

        container.innerHTML = '<div class="dashboard-header"><h1>所有问题</h1><a href="#/questions/new" class="btn">创建新问题</a></div><div class="questions-list" id="questions-list"></div><div class="loading-more" id="loading-more" style="display:none">加载中...</div>';

        loadPage(container);
    }

    function loadPage(container) {
        if (isLoading) return;
        isLoading = true;

        var loadingEl = document.getElementById('loading-more');
        if (loadingEl) loadingEl.style.display = 'block';

        API.get('/api/v1/questions/all?page=' + currentPage + '&pageSize=' + pageSize).then(function(data) {
            totalQuestions = data.total;
            var questions = data.questions || [];
            allQuestions = allQuestions.concat(questions);
            loadedQuestions = allQuestions.length;

            renderQuestions(container);

            isLoading = false;
            isRendering = false;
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
            isRendering = false;
            if (loadingEl) loadingEl.innerHTML = '加载失败';
        });
    }

    function renderQuestions(container) {
        var list = document.getElementById('questions-list');
        if (!list) return;

        // Only render new questions that haven't been rendered yet
        var html = '';
        var startIndex = Math.max(0, allQuestions.length - pageSize);
        for (var i = startIndex; i < allQuestions.length; i++) {
            var q = allQuestions[i];
            if (q._rendered) continue;
            q._rendered = true;

            var badgeClass = q.status === 'revealed' ? 'badge-revealed' : 'badge-pending';
            var badgeText = q.status === 'revealed' ? '已揭晓' : '等待揭晓';
            var followClass = q.is_followed ? 'follow-btn following' : 'follow-btn';
            var followText = q.is_followed ? '已关注' : '关注';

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
                    '<button class="' + followClass + '" data-id="' + q.id + '" onclick="Dashboard.toggleFollow(this, ' + q.id + ')">' + followText + '</button>' +
                '</div></div>';
        }

        list.innerHTML += html;
        startCountdowns(container);
    }

    function toggleFollow(btn, questionId) {
        var isFollowing = btn.classList.contains('following');

        if (isFollowing) {
            API.del('/api/v1/questions/' + questionId + '/follow').then(function() {
                btn.classList.remove('following');
                btn.textContent = '关注';
                for (var i = 0; i < allQuestions.length; i++) {
                    if (allQuestions[i].id === questionId) {
                        allQuestions[i].is_followed = false;
                        break;
                    }
                }
            }).catch(function() {});
        } else {
            API.post('/api/v1/questions/' + questionId + '/follow').then(function() {
                btn.classList.add('following');
                btn.textContent = '已关注';
                for (var i = 0; i < allQuestions.length; i++) {
                    if (allQuestions[i].id === questionId) {
                        allQuestions[i].is_followed = true;
                        break;
                    }
                }
            }).catch(function() {});
        }
    }

    function startCountdowns(container) {
        var els = container.querySelectorAll('.countdown');
        if (els.length === 0) return;

        if (countdownInterval) clearInterval(countdownInterval);

        function update() {
            var now = Date.now();
            for (var i = 0; i < els.length; i++) {
                var el = els[i];
                if (el.dataset.expired) continue;

                var revealTime = new Date(el.getAttribute('data-reveal-time')).getTime();
                var diff = revealTime - now;

                if (diff <= 0) {
                    el.dataset.expired = 'true';
                    el.textContent = '揭晓时间已到，正在刷新...';
                    refreshQuestion(el, container);
                    continue;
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

    function refreshQuestion(countdownEl, container) {
        var card = countdownEl.closest('.question-card');
        if (!card) return;
        var link = card.querySelector('.question-header h3 a');
        if (!link) return;
        var href = link.getAttribute('href');
        var match = href.match(/#\/questions\/(\d+)$/);
        if (!match) return;
        var questionId = match[1];

        API.get('/api/v1/questions/' + questionId).then(function(q) {
            var isRevealed = q.status === 'revealed';
            // Update the card in place
            var badge = card.querySelector('.badge');
            if (badge) {
                badge.className = 'badge ' + (isRevealed ? 'badge-revealed' : 'badge-pending');
                badge.textContent = isRevealed ? '已揭晓' : '等待揭晓';
            }
            countdownEl.textContent = isRevealed
                ? '揭晓于 ' + formatDate(q.revealed_at)
                : '等待揭晓';

            // If still pending, it will be picked up by the next countdown tick
            if (!isRevealed) {
                countdownEl.dataset.expired = '';
            }
        }).catch(function() {
            // On error, just show a message instead of triggering a full re-render
            countdownEl.textContent = '刷新失败，请手动刷新';
        });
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
        toggleFollow: toggleFollow
    };
})();
