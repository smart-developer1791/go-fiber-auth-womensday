# 🌸 International Women's Day Authentication

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Fiber](https://img.shields.io/badge/Fiber-v2-00ACD7?style=for-the-badge&logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-3-003B57?style=for-the-badge&logo=sqlite&logoColor=white)
![Tailwind](https://img.shields.io/badge/Tailwind-3-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white)
![Alpine.js](https://img.shields.io/badge/Alpine.js-3-8BC0D0?style=for-the-badge&logo=alpine.js&logoColor=white)
![Render](https://img.shields.io/badge/Deploy%20on-Render-46E3B7?style=for-the-badge&logo=render)

✨ Elegant 3D authentication system celebrating International Women's Day with floral animations, floating petals, butterflies, and immersive SVG effects.

## ✨ Features

- 🌹 Detailed SVG roses, lilies, orchids, and tulips
- 🦋 Animated butterflies with wing-flap effects
- 🌸 Floating petals and sparkle particles
- 8️⃣ Elegant "8" figure formed by flowers
- 🎀 Flowing golden ribbons
- 🔮 Glassmorphism UI with soft gradients
- ⚡ Real-time async form validation
- 🔐 Password strength meter
- ✅ Pure Go SQLite (no CGO required)
- 📱 Mobile responsive design

## 🔑 Demo Credentials

- **Email:** demo@womensday.com
- **Password:** demo123456
- **Phone:** +1 (555) 867-5309

## 🚀 Quick Start

Clone the repository:

```bash
git clone https://github.com/smart-developer1791/go-fiber-auth-womensday
cd go-fiber-auth-womensday
```

Initialize dependencies and run:

```bash
go mod tidy
go run .
```

Open http://localhost:3000 in your browser.

## 🛠️ Tech Stack

| Component | Technology |
|-----------|------------|
| Backend | Go Fiber v2 |
| Database | SQLite (glebarez/sqlite) |
| ORM | GORM |
| Frontend | Alpine.js + Tailwind CSS |
| Animations | Pure SVG + CSS |

## 📁 Project Structure

```text
go-fiber-auth-womensday/
|-- main.go            # Server, routes, handlers
|-- go.mod             # Go modules
|-- render.yaml        # Render deployment
|-- .gitignore
|-- README.md
`-- templates/
    |-- login.html     # Login with pink theme
    |-- register.html  # Register with purple theme
    `-- dashboard.html # User dashboard
```

## 🔌 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/login` | Login page |
| GET | `/register` | Registration page |
| GET | `/dashboard` | User dashboard |
| POST | `/api/login` | Authenticate user |
| POST | `/api/register` | Create account |
| POST | `/api/logout` | End session |
| POST | `/api/validate/email` | Validate email |
| POST | `/api/validate/password` | Validate password |

## 🎨 Visual Effects

- 🌹 Detailed rose, lily, orchid, and tulip SVG symbols
- 🦋 Butterflies with animated wing-flapping
- 8️⃣ Figure "8" decorated with flowers
- 🌸 Floating petals with rotation animations
- 💖 Heart symbols with pulse effect
- 💎 Pearl and diamond decorations
- ✨ Golden sparkle particles
- 🎀 Flowing ribbon animations

---

## 🚢 Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
