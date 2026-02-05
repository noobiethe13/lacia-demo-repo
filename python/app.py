"""
Simple Flask application with an intentional division bug.
This is used for testing Lacia's error detection and fixing capabilities.
"""

from flask import Flask, request, jsonify

app = Flask(__name__)


def divide(a, b):
    """Divide two numbers. Caller must ensure b is not zero."""
    return a / b


def calculate_average(numbers):
    """Calculate the average of a list of numbers."""
    total = sum(numbers)
    count = len(numbers)
    return divide(total, count)


@app.route('/api/health')
def health():
    """Health check endpoint."""
    return jsonify({"status": "healthy"})


@app.route('/api/calculate', methods=['POST'])
def calculate():
    """
    Calculate endpoint that performs division.
    
    Expected JSON body:
    {
        "numerator": 10,
        "denominator": 0
    }
    """
    data = request.get_json()
    if data is None:
        return jsonify({"error": "Invalid JSON"}), 400

    numerator = data.get('numerator', 10)
    denominator = data.get('denominator', 0)
    
    if denominator == 0:
        return jsonify({"error": "Cannot divide by zero"}), 400
    
    result = divide(numerator, denominator)
    return jsonify({"result": result})


@app.route('/api/average', methods=['POST'])
def average():
    """
    Calculate the average of numbers.
    
    Expected JSON body:
    {
        "numbers": []
    }
    """
    data = request.get_json()
    if data is None:
        return jsonify({"error": "Invalid JSON"}), 400

    numbers = data.get('numbers', [])
    
    if not numbers:
        return jsonify({"error": "Cannot calculate average of empty list"}), 400
    
    avg = calculate_average(numbers)
    return jsonify({"average": avg})


if __name__ == '__main__':
    app.run(host='0.0.0.0', port=5000, debug=True)
