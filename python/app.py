"""
Simple Flask application with an intentional division bug.
This is used for testing Lacia's error detection and fixing capabilities.
"""

from flask import Flask, request, jsonify

app = Flask(__name__)


def divide(a, b):
    """Divide two numbers. Checks for zero denominator."""
    if b == 0:
        raise ValueError("Cannot divide by zero")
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
        "denominator": 0  # This will cause a ValueError which is handled
    }
    """
    data = request.get_json()
    numerator = data.get('numerator', 10)
    denominator = data.get('denominator', 0)
    
    try:
        result = divide(numerator, denominator)
        return jsonify({"result": result})
    except ValueError as e:
        return jsonify({"error": str(e)}), 400


@app.route('/api/average', methods=['POST'])
def average():
    """
    Calculate the average of numbers.
    
    Expected JSON body:
    {
        "numbers": []  # Empty list will cause ValueError which is handled
    }
    """
    data = request.get_json()
    numbers = data.get('numbers', [])
    
    try:
        avg = calculate_average(numbers)
        return jsonify({"average": avg})
    except ValueError as e:
        return jsonify({"error": str(e)}), 400


if __name__ == '__main__':
    app.run(host='0.0.0.0', port=5000, debug=True)
