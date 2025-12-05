from flask import Flask
from src.handlers.slack_handlers import slack_bp
from src.handlers.github_handlers import github_bp
import logging

# Configure logging
logging.basicConfig(level=logging.INFO)

app = Flask(__name__)

app.register_blueprint(slack_bp)
app.register_blueprint(github_bp)

@app.route('/')
def health_check():
    return "OK", 200

if __name__ == "__main__":
    app.run(port=3000)
