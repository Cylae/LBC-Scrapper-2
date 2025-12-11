# RAM Monitor - Crucial Ballistix

## Overview

RAM Monitor is a standalone Command Line Interface (CLI) tool designed to monitor eBay for specific "Crucial Ballistix" RAM memory kits (specifically 2x16GB configurations). It runs in the background, checking for new listings at random intervals, and alerts you via a real-time dashboard while saving all valid offers to a CSV file.

**Target:** Crucial Ballistix 32GB Kits (BL2K16G32C16U4B, etc.)
**Price Limit:** 160.00 € (or less)
**Platform:** Windows (Native .exe)

## Features

- **Real-Time Dashboard:** A clean, auto-refreshing console interface showing the latest status and offers.
- **CSV Export:** Automatically appends every valid offer to `resultats_ram.csv` for historical tracking and analysis.
- **Bot-Resistant:** Uses random sleep intervals (2-5 minutes) and rotates User-Agents to mimic human behavior.
- **Robust:** Handles network errors and temporary outages gracefully without crashing.

## Installation

No installation is required. This is a portable application.

1. Download the `ram-monitor.exe` file.
2. Place it in a folder of your choice (e.g., `Documents/RAM_Monitor`).

## Usage

1. **Launch:** Double-click `ram-monitor.exe`.
2. **Monitor:** The window will open and immediately start searching.
   - **Status:** Shows if it's currently scanning or sleeping.
   - **Offers:** Displays the last 10 found offers in a table.
3. **Stop:** To close the application, simply close the window or press `Ctrl+C`.

**Output:** A file named `resultats_ram.csv` will be created in the same directory. You can open this file with Excel, LibreOffice, or Google Sheets.

---

## Vue d'ensemble (Français)

RAM Monitor est un outil en ligne de commande (CLI) autonome conçu pour surveiller eBay à la recherche de kits de mémoire RAM "Crucial Ballistix" spécifiques (configurations 2x16Go). Il fonctionne en arrière-plan, vérifiant les nouvelles annonces à intervalles aléatoires, et vous alerte via un tableau de bord en temps réel tout en sauvegardant toutes les offres valides dans un fichier CSV.

**Cible :** Kits Crucial Ballistix 32Go (BL2K16G32C16U4B, etc.)
**Limite de prix :** 160,00 € (ou moins)
**Plateforme :** Windows (.exe natif)

## Fonctionnalités

- **Tableau de bord temps réel :** Une interface console propre et auto-actualisée affichant le dernier statut et les offres.
- **Export CSV :** Ajoute automatiquement chaque offre valide dans `resultats_ram.csv` pour un suivi historique.
- **Anti-Bot :** Utilise des intervalles de pause aléatoires (2 à 5 minutes) et change d'identifiant navigateur (User-Agent) pour imiter un comportement humain.
- **Robuste :** Gère les erreurs réseau et les pannes temporaires sans planter.

## Installation

Aucune installation n'est requise. C'est une application portable.

1. Téléchargez le fichier `ram-monitor.exe`.
2. Placez-le dans un dossier de votre choix (ex: `Documents/RAM_Monitor`).

## Utilisation

1. **Lancer :** Double-cliquez sur `ram-monitor.exe`.
2. **Surveiller :** La fenêtre s'ouvrira et commencera immédiatement la recherche.
   - **Statut :** Indique si une recherche est en cours ou si le programme est en pause.
   - **Offres :** Affiche les 10 dernières offres trouvées dans un tableau.
3. **Arrêter :** Pour fermer l'application, fermez simplement la fenêtre ou appuyez sur `Ctrl+C`.

**Résultats :** Un fichier nommé `resultats_ram.csv` sera créé dans le même répertoire. Vous pouvez l'ouvrir avec Excel, LibreOffice ou Google Sheets.

---

## Technical Details / Détails Techniques

### Architecture
- **Language:** Go (Golang) 1.24+
- **External Libraries:**
  - `github.com/PuerkitoBio/goquery`: For HTML parsing (jQuery-like syntax).
  - `text/tabwriter`: Standard library for aligning text in the console.

### Compilation

If you want to modify or compile the source code yourself:

1. **Prerequisites:** Install Go from [go.dev](https://go.dev/dl/).
2. **Clone/Unzip:** Extract the project files.
3. **Dependencies:** Run `go mod tidy` in the project root.
4. **Build (Windows):**
   ```bash
   GOOS=windows GOARCH=amd64 go build -o ram-monitor.exe
   ```
5. **Build (Linux/Mac):**
   ```bash
   go build -o ram-monitor
   ```

### Logic
- **Scraping:** The tool targets eBay's search results page sorted by "Newly Listed" (`_sop=10`).
- **Parsing:** It looks for items with class `.s-item`, parses the title and price.
- **Filtering:**
  - Keywords: Must contain "Crucial" AND "Ballistix".
  - Capacity: Must contain "32GB", "32Go", or "2x16".
  - Price: Must be <= 160.00.
- **Persistence:** Offers are appended to the CSV file immediately. The file is opened and closed for each write to ensure data safety in case of power loss.
