# RAM Monitor / Moniteur RAM

A robust, standalone Windows application to monitor the price and availability of **Crucial Ballistix 32GB RAM** kits on eBay. It targets listings under 160€.

*Une application Windows robuste et autonome pour surveiller le prix et la disponibilité des kits de RAM **Crucial Ballistix 32GB** sur eBay. Elle cible les annonces à moins de 160€.*

---

## 🇬🇧 English Documentation

### Introduction
RAM Monitor is a specialized tool designed to automate the tedious process of checking eBay for specific hardware deals. It focuses on the "Crucial Ballistix 32GB" memory kits, which are often sought after for their performance/price ratio. Instead of manually refreshing pages, this tool does it for you, filtering results by price and specific keywords.

### How it Works (Educational)
This tool is a **Web Scraper**. It simulates a human user browsing eBay.
1.  **Request:** It sends a request to eBay's server asking for the search results page, just like your web browser (Chrome, Firefox) does.
2.  **Parsing:** It receives the raw HTML code of the page. It then uses a library (`goquery`) to "read" this code, looking for specific elements (CSS Selectors) that contain the product title, price, and link.
    - *Note:* eBay uses different layouts (`.s-item` or `.s-card`). The tool is smart enough to detect which one is being served and adapt accordingly.
3.  **Filtering:** It checks if the title contains the right keywords (e.g., "32GB", "Ballistix") and if the price is below your target (160€).
4.  **Anti-Detection:** To avoid being blocked by eBay (who dislikes bots), the tool:
    - Waits for a random amount of time (45 to 120 seconds) between checks.
    - Changes its "User-Agent" (identity card of the browser) randomly.
    - Mimics standard browser headers (Accept-Language, Referer, etc.).

### Technical Architecture
- **Language:** Go (Golang) - chosen for its speed, concurrency support, and ability to compile into a single, static binary (no dependencies like Python's pip).
- **Libraries:**
    - `net/http`: For sending web requests.
    - `github.com/PuerkitoBio/goquery`: A jQuery-like library for parsing HTML.
    - `encoding/csv`: For data persistence.
- **Stealth Strategy:** The scraper sets a `Referer` to Google to look like organic traffic and rotates common User-Agent strings to appear as different devices.
- **Robustness & Testing:** The codebase includes a gigantic stress-testing suite (simulating parsing 50,000 items and 50,000 concurrent file I/O operations). The I/O logic was optimized to leverage Mutex locks and OS file-descriptor limits retries, ensuring 100% functionality under the most demanding loads. To run the tests, execute `go test -v -cover -race -timeout 10m ./...`.

### How to Run (User Guide)
1.  **Download:** Get the `ram_monitor.exe` file.
2.  **Run:** Double-click the file. A black console window will appear.
3.  **Monitor:**
    - The tool will start checking eBay immediately.
    - If it finds a match, it will print the Title, Price, and Link in the console.
    - It will also save these details to a `results.csv` file in the same folder (you can open this with Excel).
4.  **Stop:** Press `Ctrl+C` in the console window to stop the program.

### Troubleshooting "Bot Protection"
If you see messages like:
> `[!] You might be blocked by eBay's bot protection.`

- **Why?** eBay has detected that the traffic is automated or coming from a suspicious IP (like a VPN or cloud server).
- **Solution:** Run this tool from a normal residential internet connection (Home Wi-Fi/Ethernet). Avoid VPNs. The tool is designed to be stealthy on standard connections.

### Compilation Instructions (For Developers)
If you want to build the `.exe` from the source code yourself:
1.  Install [Go](https://go.dev/dl/) (version 1.20+).
2.  Open a terminal/command prompt in the project folder.
3.  Run: `go build -o ram_monitor.exe main.go`

---

## 🇫🇷 Documentation Française

### Introduction
RAM Monitor est un outil spécialisé conçu pour automatiser la recherche de bonnes affaires sur eBay pour du matériel informatique spécifique. Il se concentre sur les kits de mémoire "Crucial Ballistix 32GB", souvent recherchés pour leur rapport performance/prix. Au lieu d'actualiser manuellement les pages, cet outil le fait pour vous, en filtrant les résultats par prix et mots-clés.

### Fonctionnement (Pédagogique)
Cet outil est un **Web Scraper** (gratoteur de web). Il simule un utilisateur humain naviguant sur eBay.
1.  **Requête :** Il envoie une demande au serveur d'eBay pour obtenir la page de résultats de recherche, exactement comme le fait votre navigateur web (Chrome, Firefox).
2.  **Analyse (Parsing) :** Il reçoit le code HTML brut de la page. Il utilise ensuite une librairie (`goquery`) pour "lire" ce code et chercher des éléments spécifiques (Sélecteurs CSS) qui contiennent le titre, le prix et le lien du produit.
    - *Note :* eBay utilise différentes mises en page (`.s-item` ou `.s-card`). L'outil est assez intelligent pour détecter celle qui est utilisée et s'adapter.
3.  **Filtrage :** Il vérifie si le titre contient les bons mots-clés (ex: "32GB", "Ballistix") et si le prix est inférieur à votre cible (160€).
4.  **Anti-Détection :** Pour éviter d'être bloqué par eBay (qui n'aime pas les robots), l'outil :
    - Attend un temps aléatoire (45 à 120 secondes) entre chaque vérification.
    - Change son "User-Agent" (la carte d'identité du navigateur) aléatoirement.
    - Imite les en-têtes standards d'un navigateur (Langue acceptée, Référant, etc.).

### Architecture Technique
- **Langage :** Go (Golang) - choisi pour sa rapidité et sa capacité à créer un exécutable unique (pas besoin d'installer Python ou des bibliothèques externes).
- **Bibliothèques :**
    - `net/http` : Pour les requêtes web.
    - `goquery` : Pour analyser le HTML comme avec jQuery.
    - `encoding/csv` : Pour sauvegarder les données.
- **Stratégie de Discrétion :** Le script prétend venir de Google (via l'en-tête `Referer`) et change d'identité (User-Agent) à chaque fois pour ressembler à un trafic naturel.
- **Robustesse & Tests :** Le projet inclut une gigantesque batterie de tests de stress (50 000 objets parsés, 50 000 accès I/O concurrents). Le code I/O a été optimisé avec des verrous (Mutex) et des "retries" pour gérer les limites des descripteurs de fichiers de l'OS, garantissant un fonctionnement à 100% même sous des charges extrêmes. Pour lancer les tests, exécutez `go test -v -cover -race -timeout 10m ./...`.

### Comment l'utiliser (Guide Utilisateur)
1.  **Téléchargement :** Récupérez le fichier `ram_monitor.exe`.
2.  **Lancement :** Double-cliquez sur le fichier. Une fenêtre console noire apparaîtra.
3.  **Surveillance :**
    - L'outil commencera à vérifier eBay immédiatement.
    - S'il trouve une correspondance, il affichera le Titre, le Prix et le Lien dans la console.
    - Il sauvegardera également ces détails dans un fichier `results.csv` dans le même dossier (ouvrable avec Excel).
4.  **Arrêt :** Appuyez sur `Ctrl+C` dans la fenêtre console pour arrêter le programme.

### Résolution des problèmes "Protection Bot"
Si vous voyez des messages comme :
> `[!] You might be blocked by eBay's bot protection.`

- **Pourquoi ?** eBay a détecté que le trafic est automatisé ou provient d'une adresse IP suspecte (comme un VPN ou un serveur cloud).
- **Solution :** Lancez cet outil depuis une connexion internet résidentielle normale (Wi-Fi/Ethernet à la maison). Évitez les VPN. L'outil est conçu pour être discret sur des connexions standards.

### Instructions de Compilation (Pour les Développeurs)
Si vous souhaitez créer l'exécutable `.exe` à partir du code source vous-même :
1.  Installez [Go](https://go.dev/dl/) (version 1.20+).
2.  Ouvrez un terminal/invite de commande dans le dossier du projet.
3.  Lancez la commande : `go build -o ram_monitor.exe main.go`
