var Share = (function() {
    var countdownInterval = null;

    function renderView(container, token) {
        if (countdownInterval) {
            clearInterval(countdownInterval);
            countdownInterval = null;
        }

        API.getPublic('/api/share/questions/' + token).then(function(q) {
            renderSharedQuestion(container, q, token);
        }).catch(function() {
            container.innerHTML = '<div class="empty-state">分享链接无效或问题不存在</div>';
        });
    }

    function renderSharedQuestion(container, q, token) {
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
            '</div>';

        startDetailCountdown(container, q, token);
    }

    function startDetailCountdown(container, q, token) {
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
                setTimeout(function() { renderView(container, token); }, 2000);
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
        renderView: renderView
    };
})();
