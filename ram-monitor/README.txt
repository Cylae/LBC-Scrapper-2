# RAM Monitor - Crucial Ballistix

Cet outil surveille les prix de la RAM Crucial Ballistix sur eBay et enregistre les offres intéressantes (<= 160 €).

## Installation

Aucune installation n'est requise. Le programme est une application portable autonome.

1. Placez le fichier `ram-monitor.exe` dans le dossier de votre choix.

## Utilisation

1. Double-cliquez sur `ram-monitor.exe` pour lancer le programme.
2. Une fenêtre de console s'ouvrira, affichant le tableau de bord de surveillance.
3. Le programme vérifie automatiquement les prix à intervalles aléatoires (entre 2 et 5 minutes).
4. Pour arrêter le programme, fermez la fenêtre ou appuyez sur `Ctrl+C`.

## Résultats

- Les résultats sont affichés en temps réel dans la console.
- Un fichier `resultats_ram.csv` est créé automatiquement dans le même dossier.
- Ce fichier contient l'historique de toutes les offres trouvées, compatible avec Excel.

## Compilation (pour développeurs)

Si vous souhaitez modifier le code source et recompiler le projet :

1. Installez Go (Golang) : https://go.dev/dl/
2. Ouvrez un terminal dans le dossier du projet `ram-monitor`.
3. Assurez-vous d'avoir les dépendances :
   `go mod tidy`
4. Compilez pour Windows :
   `go build -o ram-monitor.exe`

## Notes Techniques

- Le programme utilise des codes ANSI pour l'affichage. Il est recommandé d'utiliser le nouveau Terminal Windows ou PowerShell sur Windows 10/11 pour un affichage optimal.
