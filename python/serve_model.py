#!/usr/bin/env python3
"""
Simple Flask API for serving XGBoost predictions

This provides a REST endpoint that the Go service can call to get predictions.
In production, you might use FastAPI or a more robust serving framework.

Endpoints:
  POST /predict - Accept features JSON, return predictions
  GET /health - Health check endpoint
"""

import os
import json
from flask import Flask, request, jsonify
import xgboost as xgb
import numpy as np
import pandas as pd

app = Flask(__name__)

# Load model at startup
MODEL_PATH = os.getenv('MODEL_PATH', 'data/models/receiving_xgb.json')
model = None

def load_model():
    """Load the trained XGBoost model"""
    global model
    print(f"Loading model from {MODEL_PATH}")
    model = xgb.XGBRegressor()
    model.load_model(MODEL_PATH)
    print(f"Model loaded successfully. Features: {model.feature_names_in_}")

@app.route('/health', methods=['GET'])
def health():
    """Health check endpoint"""
    return jsonify({
        'status': 'healthy',
        'model_loaded': model is not None
    })

@app.route('/predict', methods=['POST'])
def predict():
    """
    Predict receiving yards for player-game features

    Expected input JSON:
    {
        "features": [
            {
                "week": 5,
                "targets": 8,
                "receptions": 5,
                ... (all feature columns)
            },
            ...
        ]
    }

    Returns:
    {
        "predictions": [65.3, 42.1, ...]
    }
    """
    try:
        data = request.get_json()

        if 'features' not in data:
            return jsonify({'error': 'Missing "features" field'}), 400

        features_list = data['features']

        # Convert to DataFrame for prediction
        df = pd.DataFrame(features_list)

        # Ensure columns match model's expected features
        # Reorder columns to match training
        df = df[model.feature_names_in_]

        # Generate predictions
        predictions = model.predict(df)

        return jsonify({
            'predictions': predictions.tolist(),
            'count': len(predictions)
        })

    except Exception as e:
        return jsonify({'error': str(e)}), 500

if __name__ == '__main__':
    load_model()

    port = int(os.getenv('PORT', 5000))
    app.run(host='0.0.0.0', port=port, debug=False)
