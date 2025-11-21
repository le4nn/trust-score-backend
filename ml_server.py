#!/usr/bin/env python3
"""
Простой ML сервер для тестирования Trust Score Backend.
Этот сервер эмулирует работу ML-модели и возвращает оценку на основе простых правил.

Для запуска:
    python ml_server.py
"""

from flask import Flask, request, jsonify
import re

app = Flask(__name__)


def analyze_text(text):
    """
    Простой анализ текста для определения оценки доверия.
    В реальной системе здесь была бы ML-модель.
    """
    score = 50  # Базовая оценка
    
    # Положительные индикаторы
    if 'https' in text.lower():
        score += 10
    if any(word in text.lower() for word in ['contact', 'about', 'privacy', 'terms']):
        score += 10
    if any(word in text.lower() for word in ['secure', 'verified', 'trusted']):
        score += 15
    if re.search(r'\b\d{3}[-.]?\d{3}[-.]?\d{4}\b', text):  # Телефонный номер
        score += 5
    if '@' in text and '.' in text:  # Email
        score += 5
    
    # Негативные индикаторы
    if any(word in text.lower() for word in ['free', 'discount', 'limited time', 'act now']):
        score -= 5
    if any(word in text.lower() for word in ['100% off', '99% discount', 'absolutely free']):
        score -= 15
    if text.count('!') > 10:  # Слишком много восклицательных знаков
        score -= 10
    
    # Ограничиваем оценку в диапазоне 0-100
    score = max(0, min(100, score))
    
    return score


@app.route('/predict', methods=['POST'])
def predict():
    """
    Эндпоинт для предсказания оценки доверия.
    
    Ожидает JSON:
    {
        "text": "текст для анализа"
    }
    
    Возвращает:
    {
        "ml_score": 75.0
    }
    """
    try:
        data = request.json
        
        if not data or 'text' not in data:
            return jsonify({"error": "Missing 'text' field in request"}), 400
        
        text = data['text']
        ml_score = analyze_text(text)
        
        return jsonify({"ml_score": float(ml_score)})
    
    except Exception as e:
        return jsonify({"error": str(e)}), 500


@app.route('/health', methods=['GET'])
def health():
    """Проверка здоровья сервиса."""
    return jsonify({
        "status": "healthy",
        "service": "ml-model-server"
    })


if __name__ == '__main__':
    print("🚀 ML Model Server starting on http://localhost:5000")
    print("📡 Endpoint: POST /predict")
    print("💚 Health check: GET /health")
    app.run(host='0.0.0.0', port=5000, debug=True)
