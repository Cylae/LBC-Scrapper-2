# RAM Monitor

Ce script surveille eBay pour trouver des barrettes de RAM "Crucial Ballistix BL2K16G32C16U4B" en dessous d'un certain prix.

## Prérequis

- Windows 10 ou 11 (ou Linux/macOS)
- Python 3.8 ou supérieur installé (Cochez "Add Python to PATH" lors de l'installation)

## Installation Rapide (Windows)

1. Double-cliquez sur le fichier `install_and_run.bat`.
2. Le script va installer les dépendances et lancer la surveillance.

## Installation Manuelle

1. Ouvrez un terminal (PowerShell ou CMD).
2. Naviguez vers le dossier du projet.
3. Installez les dépendances :
   ```bash
   pip install -r requirements.txt
   playwright install chromium
   ```
4. Lancez le script :
   ```bash
   python src/monitor.py
   ```

## Configuration

Vous pouvez modifier les mots-clés et le prix maximum en éditant le fichier `src/monitor.py` :

```python
KEYWORDS = ["BL2K16G32C16U4B", "BL2K16G32C16U4BL", "BL2K16G32C16"]
MAX_PRICE = 160
```

## Fonctionnement

Le script vérifie eBay toutes les 2 à 5 minutes (aléatoire) pour éviter d'être bloqué. Si un article correspondant est trouvé, il l'affiche dans la console et l'enregistre dans `monitor.log`.

**Note :** Le script utilise `playwright` (un moteur de navigateur) pour contourner les protections anti-bot basiques d'eBay. Il tourne en arrière-plan (mode "headless"). Si vous souhaitez voir le navigateur s'ouvrir, modifiez la ligne suivante dans `src/monitor.py` :

```python
browser = p.chromium.launch(headless=False)
```
