@echo off
title Surveillance RAM Crucial Ballistix
echo ======================================================
echo   INSTALLATION ET LANCEMENT DE LA SURVEILLANCE
echo   Cible : Crucial Ballistix BL2K16G32C16U4B
echo ======================================================
echo.

REM --- 1. VERIFICATION DE PYTHON ---
python --version >nul 2>&1
IF %ERRORLEVEL% NEQ 0 (
    echo [ERREUR] Python n'est pas detecte.
    echo Veuillez installer Python depuis https://www.python.org/downloads/
    echo et cochez la case "Add Python to PATH" lors de l'installation.
    pause
    exit
)

REM --- 2. INSTALLATION DES DEPENDANCES ---
echo [INFO] Installation des dependances...
pip install -r requirements.txt
echo [INFO] Installation des navigateurs pour Playwright...
playwright install chromium

REM --- 3. LANCEMENT ---
echo.
echo [INFO] Lancement du script...
python src/monitor.py

pause
