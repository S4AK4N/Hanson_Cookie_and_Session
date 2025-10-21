// ページ読み込み時に実行
document.addEventListener('DOMContentLoaded', () => {
    updateStatus();
    checkHealth();
    displayCookies();
    
    // 定期的に Cookie を更新
    setInterval(displayCookies, 2000);
});

/**
 * ステータスを更新
 */
function updateStatus() {
    const statusEl = document.getElementById('status');
    statusEl.textContent = 'OK - サーバに接続中...';
}

/**
 * ヘルスチェックを実行
 */
async function checkHealth() {
    try {
        const response = await fetch('/api/health', {
            method: 'GET',
            headers: {
                'Content-Type': 'application/json'
            },
            credentials: 'include'  // Cookie を送信
        });

        const data = await response.json();
        
        const healthEl = document.getElementById('health-result');
        if (data.ok) {
            healthEl.innerHTML = `
                <p style="color: green; font-weight: bold;">✓ ヘルスチェック成功</p>
                <pre>${JSON.stringify(data, null, 2)}</pre>
            `;
            document.getElementById('status').textContent = '接続OK';
        } else {
            healthEl.innerHTML = `<p style="color: red;">✗ ヘルスチェック失敗</p>`;
        }
    } catch (error) {
        document.getElementById('health-result').innerHTML = `
            <p style="color: red;">✗ エラー: ${error.message}</p>
        `;
        document.getElementById('status').textContent = 'エラー';
    }
}

/**
 * 現在の Cookie を表示
 */
function displayCookies() {
    const cookieEl = document.getElementById('cookie-display');
    
    if (document.cookie) {
        const cookies = document.cookie.split(';').map(c => c.trim());
        let html = '<table class="cookie-table">\n';
        html += '<tr><th>名前</th><th>値</th></tr>\n';
        
        cookies.forEach(cookie => {
            const [name, value] = cookie.split('=');
            html += `<tr><td>${escapeHtml(name)}</td><td>${escapeHtml(value || '')}</td></tr>\n`;
        });
        
        html += '</table>';
        cookieEl.innerHTML = html;
    } else {
        cookieEl.innerHTML = '<p>Cookie がありません</p>';
    }
}

/**
 * HTML エスケープ
 */
function escapeHtml(text) {
    const map = {
        '&': '&amp;',
        '<': '&lt;',
        '>': '&gt;',
        '"': '&quot;',
        "'": '&#039;'
    };
    return text.replace(/[&<>"']/g, m => map[m]);
}
