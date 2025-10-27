# Cookie & Session ハンズオン

Go と vanilla JavaScript で学ぶ Cookie とセッション管理の実装。

## 🎯 このプロジェクトで学べること

- **Cookie の仕組み**：HttpOnly / Secure / SameSite 属性の役割
- **セッション管理**：サーバ側でのセッションストア実装（メモリベース）
- **認証フロー**：ログイン/ログアウトの実装
- **Middleware パターン**：認証が必要な API の保護

## 🚀 クイックスタート

```bash
# サーバ起動
go run ./backend/main.go

# ブラウザで開く
open http://localhost:8080
```

## 📁 プロジェクト構成

```
.
├── backend/
│   ├── main.go              # エントリポイント & ルーティング
│   ├── session/
│   │   ├── config.go        # 環境変数から設定読み込み
│   │   └── store.go         # メモリセッションストア（TTL管理 + GC）
│   ├── cookie/
│   │   └── helper.go        # Cookie 発行/削除ヘルパ
│   └── auth/
│       ├── handlers.go      # login/logout/me/counter ハンドラ
│       └── middleware.go    # セッション検証ミドルウェア
└── public/
    ├── index.html           # UI
    ├── app.js               # API 呼び出し処理
    └── style.css            # スタイル
```

## 🔌 API エンドポイント

| エンドポイント | メソッド | 認証 | 説明 |
|--------------|---------|------|------|
| `/api/health` | GET | ❌ | ヘルスチェック |
| `/api/login` | POST | ❌ | ログイン（セッション作成） |
| `/api/logout` | POST | ❌ | ログアウト（セッション削除） |
| `/api/me` | GET | ✅ | ログイン中のユーザ情報 |
| `/api/counter` | POST | ✅ | セッション別カウンタ |

## 🛡️ セキュリティ機能

- **HttpOnly Cookie**：JavaScript から SessionID にアクセス不可（XSS 対策）
- **Secure 属性**：HTTPS 通信時のみ Cookie 送信（環境変数で制御）
- **SameSite 属性**：CSRF 攻撃対策（デフォルト: Lax）
- **TTL 管理**：セッション有効期限（デフォルト: 20分）
- **自動 GC**：期限切れセッションの定期削除（1分間隔）

## ⚙️ 環境変数

```bash
PORT=8080                    # サーバポート（デフォルト: 8080）
SESSION_TTL=20m              # セッション有効期限（デフォルト: 20分）
COOKIE_NAME=sid              # Cookie 名（デフォルト: sid）
SECURE_COOKIE=false          # Secure 属性（デフォルト: false）
SAMESITE=Lax                 # SameSite 属性（Lax/Strict/None）
```

## 📝 使い方

1. **ログイン**
   - ユーザID を入力して「ログイン」ボタンをクリック
   - サーバがセッションを作成し、HttpOnly Cookie で SessionID を返却

2. **認証が必要な操作**
   - 「ユーザ情報取得」：`/api/me` で現在のユーザID を取得
   - 「カウントアップ」：`/api/counter` でセッション別カウンタをインクリメント

3. **ログアウト**
   - 「ログアウト」ボタンでセッションと Cookie を削除

4. **Cookie の確認**
   - 開発者ツール → Application → Cookies
   - `sid` Cookie が **HttpOnly** になっているか確認

## 🔍 デバッグ

```bash
# ログイン
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"userID":"test-user"}' \
  -c cookies.txt

# ユーザ情報取得
curl http://localhost:8080/api/me -b cookies.txt

# カウンタ
curl -X POST http://localhost:8080/api/counter -b cookies.txt

# ログアウト
curl -X POST http://localhost:8080/api/logout -b cookies.txt
```

## 📚 技術スタック

- **バックエンド**：Go 1.22+ / 標準ライブラリのみ
- **フロントエンド**：Vanilla JavaScript（Fetch API）
- **セッションストア**：インメモリ（`map[string]*Session` + `sync.RWMutex`）

## 📖 学習リソース

このプロジェクトは「最小ステップ・最適コミット粒度」で実装されています。

各コミットで以下を学べます：
- ステップ01-03：基本的な HTTP サーバとフロントエンド
- ステップ04-05：セッションストアと Cookie 操作
- ステップ06-07：認証機構と保護された API
- ステップ08：フロントエンド統合

---

**ライセンス**: MIT
