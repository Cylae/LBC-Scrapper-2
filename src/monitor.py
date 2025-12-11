import time
import random
import logging
import sys
from datetime import datetime
from playwright.sync_api import sync_playwright

# Configuration
KEYWORDS = ["BL2K16G32C16U4B", "BL2K16G32C16U4BL", "BL2K16G32C16"]
MAX_PRICE = 160
EBAY_URL = "https://www.ebay.fr/sch/i.html?_nkw=BL2K16G32C16U4B&_sacat=0&_sop=15"

# Setup logging
logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s - %(levelname)s - %(message)s",
    handlers=[
        logging.StreamHandler(sys.stdout),
        logging.FileHandler("monitor.log", encoding="utf-8")
    ]
)

def clean_price(text):
    if not text:
        return None
    # Remove currency symbols and spaces
    text = text.replace(" ", "").replace("EUR", "").replace("€", "")
    # Extract number
    import re
    match = re.search(r"(\d+(?:[,.]\d+)?)", text)
    return float(match.group(1).replace(",", ".")) if match else None

def check_ebay(page):
    results = []
    try:
        logging.info("Vérification eBay...")
        page.goto(EBAY_URL)

        # Wait for the items list to load
        try:
            page.wait_for_selector("li.s-item", timeout=10000)
        except Exception:
            logging.warning("Timeout ou aucun résultat trouvé sur la page.")
            return []

        items = page.query_selector_all("li.s-item")

        for item in items:
            try:
                title_elem = item.query_selector(".s-item__title")
                if not title_elem:
                    continue

                title = title_elem.inner_text().strip()
                if "Shop on eBay" in title:
                    continue

                # Keyword filtering
                if any(k.lower() in title.lower() for k in KEYWORDS):
                    price_elem = item.query_selector(".s-item__price")
                    if not price_elem:
                        continue

                    price_text = price_elem.inner_text()
                    price = clean_price(price_text)

                    if price and price <= MAX_PRICE:
                        link_elem = item.query_selector("a.s-item__link")
                        link = link_elem.get_attribute("href") if link_elem else "N/A"
                        results.append((title, price, link))

            except Exception as e:
                logging.error(f"Erreur lors de l'analyse d'un élément: {e}")
                continue

    except Exception as e:
        logging.error(f"Erreur script eBay: {e}")

    return results

def main():
    print("============================================")
    print(" Lancement de la surveillance RAM (eBay)")
    print(f" Modèles: {', '.join(KEYWORDS)}")
    print(f" Prix Max: {MAX_PRICE} EUR")
    print("============================================")

    with sync_playwright() as p:
        # Launch browser (headless=False so user can see what's happening if they want,
        # but defaulting to True for stability. Configurable.)
        # Windows users often like to see the window.
        browser = p.chromium.launch(headless=True)
        context = browser.new_context(
            user_agent="Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/115.0.0.0 Safari/537.36",
            locale="fr-FR"
        )
        page = context.new_page()

        try:
            while True:
                found_items = check_ebay(page)

                if found_items:
                    print(f"\n!!! TROUVÉ ({len(found_items)}) !!!")
                    logging.info(f"Trouvé {len(found_items)} articles correspondant aux critères.")
                    for item in found_items:
                        msg = f" - {item[0]} : {item[1]} EUR\n   Lien: {item[2]}"
                        print(msg)
                        logging.info(msg)
                else:
                    logging.info("Rien d'intéressant pour le moment.")

                wait_time = random.randint(120, 300)
                logging.info(f"Pause de {wait_time} secondes...")
                time.sleep(wait_time)

        except KeyboardInterrupt:
            logging.info("Arrêt du script par l'utilisateur.")
        except Exception as e:
            logging.error(f"Erreur critique: {e}")
        finally:
            browser.close()

if __name__ == "__main__":
    main()
