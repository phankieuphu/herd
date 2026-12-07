# Bộ Content Quảng Cáo & Launch cho `herd`

Tất cả tài nguyên video/GIF đã được render sẵn trong `docs/images/`:
- **`docs/images/demo.mp4`** (1280×720 HD 30fps, 22s) → Đăng lên **X (Twitter), Reddit, LinkedIn, Facebook, YouTube**.
- **`docs/images/demo-vertical.mp4`** (1080×1920 Full HD 9:16, 22s) → Đăng lên **TikTok, YouTube Shorts, Facebook Reels**.
- **`docs/images/demo.gif`** (960×540, 22s) → Đã nhúng sẵn ở đầu `README.md` trên GitHub.
- Bộ bài đăng tiếng Anh cho **Show HN, X, Reddit (`r/ClaudeAI`, `r/tmux`, `r/golang`)** nằm ở `docs/launch-kit.md`.

---

## 1. Kịch bản Voiceover 22s cho TikTok / Reels / YouTube Shorts (khớp `demo-vertical.mp4`)

> **Mẹo dựng nhanh:** Ném file `docs/images/demo-vertical.mp4` vào CapCut, bật nhạc nền lo-fi/synthwave nhẹ (âm lượng 15%), đọc hoặc dùng AI voice theo đúng timeline bên dưới:

- **0:00 – 0:03 (Hook):** *"Chạy 5 con AI code cùng lúc mà cứ phải ngồi canh từng tab terminal? Bỏ đi!"*
- **0:03 – 0:07 (`herd race`):** *"Mình mới viết `herd` — gõ đúng 1 lệnh, thả Claude, Codex với Gemini đua nhau sửa cùng 1 bug trên 3 git worktree riêng biệt, không bao giờ đụng file nhau."*
- **0:07 – 0:11 (Live Sidebar):** *"Tất cả gom gọn trong 1 sidebar tmux: thấy rõ con nào đang chạy, con nào chạy subagent ngầm, đốt hết bao nhiêu đô theo thời gian thực."*
- **0:11 – 0:15 (Telegram 2 chiều — Đỉnh cao viral):** *"Đi pha cà phê mà Claude xin quyền chạy test? Điện thoại rung trên Telegram, bấm đúng 1 nút **Allow** là ở nhà nó tự chạy tiếp luôn!"*
- **0:15 – 0:19 (One-key Ship):** *"Xong việc bấm `d` xem diff, bấm `P` mở Pull Request hoặc `M` merge thẳng rồi tự dọn worktree."*
- **0:19 – 0:22 (CTA):** *"Mã nguồn mở 100%, 1 file Go duy nhất, không daemon, không nặng máy. Link GitHub ở bio — thả 1 star ủng hộ mình nhé!"*

**Hashtags:** `#ai #coding #claudecode #codex #gemini #tmux #golang #opensource #laptrinhvien #devtools`

---

## 2. Bài đăng Facebook (Group Dev VN: J2TEAM, Dev Việt Nam, AI Engineering VN)

### Mẫu A — Storytelling đời thực (Dễ kéo tương tác & share nhất)
> *(Đính kèm video `docs/images/demo.mp4`)*
>
> **Cứ chạy 4–5 con Claude Code / Codex cùng lúc là mình lại bị "lú" tab terminal, nên mình tự viết luôn tool quản lý bằng Go + tmux 🚀**
>
> Thời buổi AI code hộ như hiện nay, nỗi đau lớn nhất không còn là viết code chậm, mà là:
> 1. Mở 5–6 tab terminal xong quên mất tab nào đang sửa branch nào, tab nào đang đứng im chờ mình bấm `Yes`.
> 2. Đi pha ly cà phê quay lại thấy cả dàn AI đứng chờ bấm duyệt `go test` từ 10 phút trước 😭
> 3. Không biết giữa Claude, Codex với Gemini con nào fix cái bug khó chịu này sạch hơn.
>
> Thế là mình làm **herd** — một command center thuần terminal (1 file binary Go, **0 daemon, 0 database**, toàn bộ state lưu ngay trong tmux):
> - 🏁 **`herd race`:** Quăng 1 prompt cho Claude, Codex và Gemini chạy đua trên 3 git worktree tách biệt, rồi so diff chọn bản ngon nhất.
> - 📱 **Duyệt AI từ xa qua Telegram:** Rời bàn phím là Telegram tự báo kèm màn hình lệnh nó sắp chạy + nút `[✅ Allow]` `[❌ Deny]` `[👀 Diff]`. Ngồi quán cà phê vẫn điều khiển được đàn AI ở nhà.
> - 🛡️ **Auto-pilot guardrails:** Tự duyệt mấy lệnh an toàn (`git status`, `go test`, `npm test`), tự chặn lệnh nguy hiểm (`rm -rf`, `git push --force`).
> - 💸 **Cost HUD:** Tự đọc transcript JSONL tính luôn mỗi agent đốt hết bao nhiêu USD ngay trên sidebar.
> - 🚀 **1 phím đẩy code:** `d` xem diff, `P` đẩy nhánh mở PR luôn, `M` merge sạch rồi tự dọn worktree.
>
> Cài thử trong 10 giây (macOS / Linux):
> ```sh
> brew install phankieuphu/tap/herd && herd
> ```
>
> Full mã nguồn mở (MIT) tại: https://github.com/phankieuphu/herd
> Anh em dev terminal dùng thử rồi cho mình xin feedback (và 1 ⭐️ khích lệ) nhé!

---

## 3. Bài đăng LinkedIn (Bản Tiếng Anh — Nhắm tới Engineering Managers & Global Devs)

> *(Đính kèm video `docs/images/demo.mp4`)*
>
> Running one AI coding agent is easy. Running **6 of them in parallel** across Claude Code, Codex, and Gemini CLI quickly turns into tab chaos and approval fatigue.
>
> I didn't want another heavy Electron app or fragile background daemon, so I built **herd** — a zero-daemon tmux command center in a single Go binary.
>
> What makes it different:
> → **Zero daemon, zero DB:** All state lives inside tmux pane options (`@herd_*`). Switching agents is just `tmux swap-pane` — nothing restarts, scrollback never vanishes, and it works over SSH.
> → **Multi-agent Race Mode (`herd race`):** Throw one bug at Claude, Codex, and Gemini in isolated git worktrees simultaneously, compare diffs, and merge the winner.
> → **2-Way Telegram Approval:** Step away from your desk and approve/deny tool calls or inspect diffs right from Telegram (strictly locked to your `chat_id`).
> → **Auto-pilot Guardrails:** Auto-approve read/test commands while always blocking destructive ones (`auto_deny` always wins).
> → **Live Cost HUD + One-Key Ship:** Real-time USD spend parsed from transcripts, `P` to open a PR, `M` to merge & clean up the worktree.
>
> Open source (MIT): https://github.com/phankieuphu/herd
> Install: `brew install phankieuphu/tap/herd && herd`
>
> How are you managing parallel coding agents in your workflow?
>
> #AI #SoftwareEngineering #OpenSource #GoLang #DevTools #tmux #ClaudeCode

---

## 4. Dàn ý bài viết Kỹ thuật sâu cho Viblo / Dev.to / Medium

**Tiêu đề gợi ý:**
- *Tiếng Việt:* **"Mình đã dùng tmux làm 'database' không cần daemon để điều phối 10 AI Coding Agent song song như thế nào?"**
- *Tiếng Anh:* **"No Daemon, No SQLite: How I Used tmux Pane Options as a State Store for Parallel AI Coding Agents"**

**Cấu trúc 5 phần (cực dễ lên Trending):**
1. **Bài toán thực tế:** Tại sao chạy song song Claude Code + Codex + Gemini dễ gây đụng file, mất tập trung vì approval fatigue, và vì sao các tool có background daemon hay bị crash/lệch state.
2. **Kiến trúc Zero-Daemon của `herd`:** Giải thích trick dùng `@herd_*` pane options làm state store, `list-panes -a -F` đọc toàn bộ state trong 1 lệnh, và `swap-pane` + `placeholder` để đổi agent không mất scrollback.
3. **Phát hiện trạng thái chính xác (Hooks + Screen Scraping + Transcript JSONL):** Vì sao chỉ dùng hook là chưa đủ (permission prompt hiện trước hook) và chỉ scrape màn hình dễ nhấp nháy (debouncer 2s + đếm background subagent từ JSONL).
4. **Duyệt từ xa qua Telegram & Auto-pilot Guardrails:** Cách gửi preview lệnh + Inline Keyboard, xác thực `chat_id`, và thiết kế `auto_deny` luôn thắng `auto_allow`.
5. **Demo `herd race` & Lời mời đóng góp:** Nhúng `demo.gif`, hướng dẫn cài đặt 1 dòng và kêu gọi star/PR.
