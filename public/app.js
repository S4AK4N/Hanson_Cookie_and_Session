// ページ読み込み時に実行
document.addEventListener('DOMContentLoaded', () => {
    checkLoginStatus();
    checkHealth();
    displayCookies();
    
    // 定期的に Cookie を更新
    setInterval(displayCookies, 2000);
});

/**
 * ログイン状態を確認
 */
async function checkLoginStatus() {
    try {
        const response = await fetch('/api/me', {
            method: 'GET',
            credentials: 'include'
        });

        if (response.ok) {
            const data = await response.json();
            showLoggedIn(data.userID);
        } else {
            showLoggedOut();
        }
    } catch (error) {
        showLoggedOut();
    }
}

/**
 * ログイン処理
 */
async function login() {
    const userID = document.getElementById('user-id-input').value.trim();
    
    if (!userID) {
        alert('ユーザID を入力してください');
        return;
    }

    try {
        const response = await fetch('/api/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            credentials: 'include',
            body: JSON.stringify({ userID })
        });

        if (response.ok) {
            const data = await response.json();
            showLoggedIn(data.userID);
            alert('ログイン成功！');
        } else {
            alert('ログイン失敗');
        }
    } catch (error) {
        alert('エラー: ' + error.message);
    }
}

/**
 * ログアウト処理
 */
async function logout() {
    try {
        await fetch('/api/logout', {
            method: 'POST',
            credentials: 'include'
        });
        
        showLoggedOut();
        alert('ログアウトしました');
    } catch (error) {
        alert('エラー: ' + error.message);
    }
}

/**
 * ユーザ情報取得
 */
async function fetchMe() {
    try {
        const response = await fetch('/api/me', {
            method: 'GET',
            credentials: 'include'
        });

        const meResult = document.getElementById('me-result');
        
        if (response.ok) {
            const data = await response.json();
            meResult.innerHTML = `
                <p style="color: green;">✓ 取得成功</p>
                <pre>${JSON.stringify(data, null, 2)}</pre>
            `;
        } else {
            meResult.innerHTML = `<p style="color: red;">✗ 認証エラー (${response.status})</p>`;
        }
    } catch (error) {
        document.getElementById('me-result').innerHTML = `<p style="color: red;">✗ ${error.message}</p>`;
    }
}

/**
 * カウンタをインクリメント
 */
async function incrementCounter() {
    try {
        const response = await fetch('/api/counter', {
            method: 'POST',
            credentials: 'include'
        });

        if (response.ok) {
            const data = await response.json();
            document.getElementById('counter-value').textContent = data.count;
        } else {
            alert('認証エラー: ログインしてください');
        }
    } catch (error) {
        alert('エラー: ' + error.message);
    }
}

/**
 * ログイン状態の UI 表示
 */
function showLoggedIn(userID) {
    document.getElementById('login-section').style.display = 'none';
    document.getElementById('user-section').style.display = 'block';
    document.getElementById('current-user').textContent = userID;
    document.getElementById('me-section').style.display = 'block';
    document.getElementById('counter-section').style.display = 'block';
}

/**
 * ログアウト状態の UI 表示
 */
function showLoggedOut() {
    document.getElementById('login-section').style.display = 'block';
    document.getElementById('user-section').style.display = 'none';
    document.getElementById('me-section').style.display = 'none';
    document.getElementById('counter-section').style.display = 'none';
    document.getElementById('user-id-input').value = '';
    document.getElementById('counter-value').textContent = '0';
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
        } else {
            healthEl.innerHTML = `<p style="color: red;">✗ ヘルスチェック失敗</p>`;
        }
    } catch (error) {
        document.getElementById('health-result').innerHTML = `
            <p style="color: red;">✗ エラー: ${error.message}</p>
        `;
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
