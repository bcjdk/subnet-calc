.PHONY: help install install-dev test lint format type-check clean build

help:
	@echo "Available commands:"
	@echo "  install      Install package"
	@echo "  install-dev  Install package with development dependencies"
	@echo "  test         Run tests"
	@echo "  lint         Run linter"
	@echo "  format       Format code"
	@echo "  type-check   Run type checker"
	@echo "  clean        Clean build artifacts"
	@echo "  build        Build package"

install:
	pip install -e .

install-dev:
	pip install -e ".[dev]"

test:
	pytest test_subnet_calc.py -v

lint:
	ruff check .

format:
	black .
	ruff check . --fix

type-check:
	mypy subnet_calc.py

clean:
	rm -rf build/
	rm -rf dist/
	rm -rf *.egg-info/
	find . -type d -name __pycache__ -exec rm -rf {} +
	find . -type f -name "*.pyc" -delete

build:
	python -m build

all: format lint type-check test