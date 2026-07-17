var Question = (function() {
    var countdownInterval = null;

    function renderCreate(container) {
        var now = new Date();
        var minStr = now.getFullYear() + '-' +
            String(now.getMonth() + 1).padStart(2, '0') + '-' +
            String(now.getDate()).padStart(2, '0') + 'T' +
            String(now.getHours()).padStart(2, '0') + ':' +
            String(now.getMinutes()).padStart(2, '0');

        container.innerHTML =
            '<div class="form-container">' +
                '<a href="#/" class="back-link">&larr; 返回</a>' +
                '<h1>创建新问题</h1>' +
                '<div class="warning">注意：一旦创建，答案将在揭晓时间之前对所有人隐藏，包括你自己。</div>' +
                '<div id="form-error" class="error" style="display:none"></div>' +
                '<form id="create-form">' +
                    '<div class="form-group">' +
                        '<label for="title">标题</label>' +
                        '<input type="text" id="title" name="title" required>' +
                    '</div>' +
                    '<div class="form-group">' +
                        '<label for="content">问题内容</label>' +
                        '<textarea id="content" name="content" rows="4" required></textarea>' +
                    '</div>' +
                    '<div class="form-group">' +
                        '<label for="answer">答案</label>' +
                        '<textarea id="answer" name="answer" rows="3" required></textarea>' +
                    '</div>' +
                    '<div class="form-group">' +
                        '<label for="reveal_time">揭晓时间</label>' +
                        '<input type="datetime-local" id="reveal_time" name="reveal_time" required min="' + minStr + '">' +
                    '</div>' +
                    '<button type="submit" class="btn">创建问题</button>' +
                '</form>' +
            '</div>';

        document.getElementById('create-form').addEventListener('submit', function(e) {
            e.preventDefault();
            var errDiv = document.getElementById('form-error');
            errDiv.style.display = 'none';

            var data = {
                title: document.getElementById('title').value,
                content: document.getElementById('content').value,
                answer: document.getElementById('answer').value,
                reveal_time: document.getElementById('reveal_time').value
            };

            API.post('/api/v1/questions', data)
                .then(function() {
                    Router.navigate('#/');
                })
                .catch(function(err) {
                    errDiv.textContent = err.message || '创建失败';
                    errDiv.style.display = 'block';
                });
        });
    }

    function renderView(container, id) {
        if (countdownInterval) {
            clearInterval(countdownInterval);
            countdownInterval = null;
        }

        API.get('/api/v1/questions/' + id).then(function(q) {
            renderQuestion(container, q);
        }).catch(function() {
            container.innerHTML = '<div class="empty-state">问题不存在</div>';
        });
    }

    function renderQuestion(container, q) {
        var statusBadge = q.status === 'revealed'
            ? '<span class="badge badge-revealed">已揭晓</span>'
            : '<span class="badge badge-pending">等待揭晓</span>';

        var answerHtml = '';
        if (q.answer) {
            answerHtml =
                '<div class="answer-section">' +
                    '<h3>答案</h3>' +
                    '<div class="answer-revealed">' + escapeHtml(q.answer) + '</div>' +
                '</div>';
        } else {
            answerHtml =
                '<div class="answer-section">' +
                    '<h3>答案</h3>' +
                    '<div class="answer-hidden">' +
                        '<p>答案将在揭晓时间后显示</p>' +
                        '<div class="countdown-large" data-reveal-time="' + q.reveal_time + '"></div>' +
                    '</div>' +
                '</div>';
        }

        var revealedMeta = '';
        if (q.status === 'revealed' && q.revealed_at) {
            revealedMeta = '<span>揭晓于 ' + formatDate(q.revealed_at) + '</span>';
        }

        container.innerHTML =
            '<div class="question-detail">' +
                '<a href="#/" class="back-link">&larr; 返回</a>' +
                '<div class="question-header">' +
                    '<h1>' + escapeHtml(q.title) + '</h1>' +
                    statusBadge +
                '</div>' +
                '<div class="question-content">' + escapeHtml(q.content) + '</div>' +
                answerHtml +
                '<div class="question-meta-detail">' +
                    '<span>揭晓时间: ' + formatDate(q.reveal_time) + '</span>' +
                    '<span>创建于 ' + formatDate(q.created_at) + '</span>' +
                    revealedMeta +
                '</div>' +
                (q.is_owner ?
                '<div class="actions">' +
                    '<button class="btn" onclick="Question.shareQuestion(\'' + q.share_token + '\')">分享链接</button> ' +
                    '<button class="btn btn-danger" onclick="Question.deleteQuestion(' + q.id + ')">删除问题</button>' +
                '</div>' : '') +
            '</div>';

        startDetailCountdown(container, q);
    }

    function startDetailCountdown(container, q) {
        if (q.status === 'revealed') return;

        var el = container.querySelector('.countdown-large');
        if (!el) return;

        function update() {
            var now = Date.now();
            var revealTime = new Date(q.reveal_time).getTime();
            var diff = revealTime - now;

            if (diff <= 0) {
                el.textContent = '揭晓时间已到，正在刷新...';
                clearInterval(countdownInterval);
                setTimeout(function() { renderView(container, q.id); }, 2000);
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

        update();
        countdownInterval = setInterval(update, 1000);
    }

    function deleteQuestion(id) {
        if (!confirm('确定要删除这个问题吗？')) return;

        API.del('/api/v1/questions/' + id)
            .then(function() {
                Router.navigate('#/');
            })
            .catch(function(err) {
                alert(err.message || '删除失败');
            });
    }

    function shareQuestion(shareToken) {
        var url = window.location.origin + '/#/share/' + shareToken;
        if (navigator.clipboard) {
            navigator.clipboard.writeText(url).then(function() {
                alert('分享链接已复制到剪贴板');
            }).catch(function() {
                prompt('复制以下链接分享:', url);
            });
        } else {
            prompt('复制以下链接分享:', url);
        }
    }

    function escapeHtml(str) {
        if (!str) return '';
        return str.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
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
        renderCreate: renderCreate,
        renderView: renderView,
        deleteQuestion: deleteQuestion,
        shareQuestion: shareQuestion
    };
})();
