# 🛡️ Trust Score Backend

Backend сервис для анализа надежности интернет-магазинов с использованием AI и ML.

## 🚀 Быстрый старт

### 1) Go зависимости
```bash
go mod download
```

### 2) Переменные окружения (.env)
Создайте файл `.env` в корне и заполните как минимум один из ключей AI (OpenRouter или Groq):
```env
# Server
PORT=8080

# AI (достаточно одного из ключей)
OPENROUTER_API_KEY=           # если используете OpenRouter
OPENROUTER_API_URL=https://openrouter.ai/api/v1/chat/completions
GROQ_API_KEY=                 # если используете Groq
GROQ_API_URL=https://api.groq.com/openai/v1/chat/completions

# ML сервер (локальный Flask)
ML_MODEL_URL=http://localhost:5000/predict

# MongoDB
MONGO_URI=mongodb://localhost:27017

# JWT
JWT_SECRET_KEY=your-super-secret-jwt-key-change-in-production
ACCESS_TOKEN_TTL=15m
REFRESH_TOKEN_TTL=168h

# Email (для восстановления пароля)
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=
SMTP_PASSWORD=
EMAIL_FROM=
FRONTEND_URL=http://localhost:3000
```

### 3) Настройка базы данных
### 🍃 База данных

Проект использует **MongoDB Atlas** - облачную базу данных MongoDB.

### Настройка MongoDB Atlas
1. Создайте аккаунт на [MongoDB Atlas](https://www.mongodb.com/atlas)
2. Создайте новый кластер (бесплатный M0 для разработки)
3. Настройте доступ:
   - Создайте пользователя БД
   - Добавьте IP адрес в Network Access
4. Получите строку подключения и обновите `MONGO_URI` в `.env`

**Преимущества MongoDB Atlas:**
- ✅ Облачная БД - не нужно настраивать сервер
- ✅ Автоматические бэкапы
- ✅ Бесплатный уровень (512MB)
- ✅ Автоматическое масштабирование
- ✅ TTL индексы для автоудаления истекших токенов

### 4) Установка и запуск ML сервера (Flask)
Рекомендуется venv, чтобы не засорять системный Python.
```bash
python3 -m venv .venv
source .venv/bin/activate
python -m pip install --upgrade pip
pip install Flask

# Запуск
python ml_server.py
# Откроется на http://localhost:5000
# Проверка: curl http://localhost:5000/health
```

### 5) Запуск Go сервера
```bash
go run ./main.go
# Будет слушать :8080 (из .env), что совпадает с фронтендом
```

### 6) Быстрые проверки (curl)
После логина получите access token и выполните:
```bash
TOKEN=<ваш_access_token>
curl -i -X POST "http://localhost:8080/api/v1/analyze" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com","provider":"openrouter","model":"mistralai/mistral-7b-instruct:free"}'

# ML здоровье
curl http://localhost:5000/health
```

## 📡 API

### 🔐 Аутентификация

**POST** `/api/v1/auth/register` - Регистрация  
**POST** `/api/v1/auth/login` - Авторизация  
**POST** `/api/v1/auth/refresh` - Обновление токенов  
**POST** `/api/v1/auth/logout` - Выход  
**GET** `/api/v1/auth/me` - Профиль пользователя  

### 🔍 Анализ (требует аутентификации)

**POST** `/api/v1/analyze` - Анализирует надежность сайта

**Headers:**
```
Authorization: Bearer <access_token>
```

**Request:**
```json
{
  "url": "https://example.com",
  "provider": "openrouter",
  "model": "mistralai/mistral-7b-instruct:free"
}
```

**Response:**
```json
{
  "trust_score": 75.5,
  "ml_score": 80.0,
  "final_score": 77.75,
  "reason": "Сайт имеет контактную информацию...",
  "available": true
}
```

### 🏥 Здоровье

**GET** `/health` - Проверка здоровья сервиса

📖 **Полная документация API**: [AUTH_API.md](./AUTH_API.md)

## 🛠 Технологии

- **Go 1.21** - Основной язык
- **Gin** - Web framework
- **MongoDB (Atlas/локально)** - База данных
- **JWT** - Аутентификация
- **bcrypt** - Хеширование паролей
- **goquery** - HTML парсинг
- **OpenRouter / Groq** - AI анализ (с выбором модели, бесплатные модели поддерживаются)
- **Flask** - ML сервер (Python)

## 📚 Документация

Полная документация: [ARCHITECTURE.md](./ARCHITECTURE.md)

## 🔐 Переменные окружения

```bash
# Server
PORT=8080

# AI
OPENROUTER_API_KEY=
OPENROUTER_API_URL=https://openrouter.ai/api/v1/chat/completions
GROQ_API_KEY=
GROQ_API_URL=https://api.groq.com/openai/v1/chat/completions

# ML
ML_MODEL_URL=http://localhost:5000/predict

# MongoDB
MONGO_URI=mongodb://localhost:27017

# JWT
JWT_SECRET_KEY=your-super-secret-jwt-key-change-in-production
ACCESS_TOKEN_TTL=15m
REFRESH_TOKEN_TTL=168h
```

## 📁 Структура

```
trust-score-backend/
├── main.go              # Точка входа
├── ml_server.py         # ML сервер на Python
├── internal/
│   ├── config/            # Конфигурация (MongoDB URI)
│   ├── database/          # MongoDB подключение и индексы
│   ├── handler/           # HTTP обработчики
│   ├── middleware/        # Middleware (аутентификация)
│   ├── models/            # MongoDB модели (User, RefreshToken)
│   ├── router/            # Настройка роутов
│   ├── service/           # Бизнес-логика (в т.ч. Analyzer, OpenRouter/Groq, ML)
│   └── utils/             # Утилиты (JWT)
└── test_mongodb.sh       # Тест MongoDB интеграции
```

## 🎯 Особенности

- ✅ **Аутентификация**: JWT токены с refresh механизмом
- ✅ **База данных**: MongoDB с MongoDB Atlas
- ✅ **Безопасность**: bcrypt хеширование, защищенные роуты
- ✅ **AI анализ**: Текст сайта через OpenRouter или Groq (с фоллбеком)
- ✅ **ML оценка**: На основе эвристик
- ✅ **Обработка ошибок**: Недоступных сайтов и API
- ✅ **Таймауты**: 10 секунд для HTTP запросов
- ✅ **CORS**: Поддержка для фронтенда
- ✅ **Локализация**: Ответы на русском языке
