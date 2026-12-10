import random
import os
import sys
from pathlib import Path
from datasets import load_dataset

PER_CATEGORY = 30   # 9カテゴリ × 30件 = 270件
BASE_URL = "https://uttc-hackathon-frontend-eta.vercel.app"
OUT_DIR = Path(os.environ.get("IMAGE_PATH", "public/images/products"))
OUT_DIR.mkdir(parents=True, exist_ok=True)

SELLER_IDS = [
    "01ARZ3NDEKTSV4RRFFQ69G5FB5", "01ARZ3NDEKTSV4RRFFQ69G5FB6",
    "01ARZ3NDEKTSV4RRFFQ69G5FB7", "01ARZ3NDEKTSV4RRFFQ69G5FB8",
    "01ARZ3NDEKTSV4RRFFQ69G5FB9", "01ARZ3NDEKTSV4RRFFQ69G5FBA",
    "01ARZ3NDEKTSV4RRFFQ69G5FC0", "01ARZ3NDEKTSV4RRFFQ69G5FC1",
    "01ARZ3NDEKTSV4RRFFQ69G5FC2", "01ARZ3NDEKTSV4RRFFQ69G5FC3",
    "01ARZ3NDEKTSV4RRFFQ69G5FC4", "01ARZ3NDEKTSV4RRFFQ69G5FC5",
    "01ARZ3NDEKTSV4RRFFQ69G5FC6", "01ARZ3NDEKTSV4RRFFQ69G5FC7",
    "01ARZ3NDEKTSV4RRFFQ69G5FC8", "01ARZ3NDEKTSV4RRFFQ69G5FC9",
    "01ARZ3NDEKTSV4RRFFQ69G5FCA", "01ARZ3NDEKTSV4RRFFQ69G5FCB",
]

TOP_TO_APP_CATEGORY = {
    "Apparel & Accessories": "ファッション",
    "Arts & Entertainment": "本・音楽・ゲーム",
    "Toys & Games": "おもちゃ・ホビー",
    "Electronics": "家電・スマホ・カメラ",
    "Cameras & Optics": "家電・スマホ・カメラ",
    "Health & Beauty": "コスメ・美容",
    "Home & Garden": "インテリア・日用品",
    "Furniture": "インテリア・日用品",
    "Office Supplies": "インテリア・日用品",
    "Sporting Goods": "スポーツ・アウトドア",
    "Food, Beverages & Tobacco": "食品・飲料",
    "Animals & Pet Supplies": "その他",
    "Baby & Toddler": "その他",
    "Other": "その他",
}

SUBCATEGORY_RULES = {
    "ファッション": [
        ("アウター", ("coat", "jacket", "outerwear", "blazer", "parka", "vest")),
        ("ボトムス", ("pants", "jeans", "shorts", "skirt", "trouser", "legging")),
        ("靴・バッグ", ("shoe", "boot", "sneaker", "sandal", "bag", "backpack", "tote", "handbag", "wallet", "purse")),
        ("アクセサリー・小物", ("jewelry", "necklace", "ring", "earring", "bracelet", "watch", "hat", "cap", "sunglass", "scarf", "belt", "glove")),
        ("トップス", ("shirt", "top", "sweater", "hoodie", "tee", "blouse", "dress", "knit", "cardigan")),
    ],
    "本・音楽・ゲーム": [
        ("漫画", ("manga", "comic", "graphic novel")),
        ("テレビゲーム", ("video game", "nintendo", "playstation", "xbox", "console", "switch")),
        ("ボードゲーム", ("board game", "card game", "chess", "puzzle")),
        ("CD・DVD・Blu-ray", ("cd", "dvd", "blu-ray", "vinyl", "record", "music", "album", "movie")),
        ("本・参考書", ("book", "magazine", "manual", "guide", "novel")),
    ],
    "おもちゃ・ホビー": [
        ("楽器・器材", ("guitar", "piano", "drum", "ukulele", "violin", "instrument", "midi", "synth", "microphone")),
        ("トレーディングカード", ("trading card", "pokemon", "tcg", "card sleeve", "deck")),
        ("プラモデル・模型", ("model", "lego", "building", "kit", "craft", "paint", "art")),
        ("フィギュア・ぬいぐるみ", ("figure", "figurine", "plush", "doll", "stuffed", "action figure")),
        ("キャラクターグッズ", ("anime", "character", "merch", "badge", "keychain", "poster")),
    ],
    "家電・スマホ・カメラ": [
        ("カメラ", ("camera", "lens", "tripod", "optic", "binocular", "photo")),
        ("スマホ・タブレット", ("phone", "smartphone", "iphone", "tablet", "ipad", "charger", "power bank", "case")),
        ("PC・周辺機器", ("computer", "laptop", "keyboard", "mouse", "monitor", "ssd", "usb", "router", "printer")),
        ("オーディオ・イヤホン", ("audio", "headphone", "earbud", "speaker", "earphone", "soundbar", "mic")),
        ("生活家電", ("appliance", "vacuum", "kettle", "purifier", "fan", "heater", "iron", "coffee maker")),
    ],
    "コスメ・美容": [
        ("香水", ("perfume", "fragrance", "cologne", "eau de", "scent")),
        ("メイクアップ", ("makeup", "lipstick", "eyeshadow", "foundation", "mascara", "blush", "cosmetic")),
        ("ヘアケア", ("hair", "shampoo", "conditioner", "brush", "comb")),
        ("美容家電・ツール", ("dryer", "straightener", "curler", "mirror", "shaver", "trimmer", "massager")),
        ("スキンケア", ("skin", "lotion", "cream", "serum", "cleanser", "moisturizer", "sunscreen", "soap")),
    ],
    "インテリア・日用品": [
        ("家具・照明", ("furniture", "table", "chair", "stool", "lamp", "light", "shelf", "desk", "sofa")),
        ("キッチン・食器", ("kitchen", "dining", "cookware", "mug", "cup", "plate", "bowl", "pan", "pot", "bottle", "knife")),
        ("文房具", ("office", "pen", "pencil", "notebook", "paper", "planner", "stationery", "folder", "stapler")),
        ("寝具・ファブリック", ("bedding", "pillow", "blanket", "sheet", "towel", "rug", "curtain", "cushion")),
        ("雑貨・小物", ("decor", "vase", "clock", "candle", "plant", "storage", "basket", "frame")),
    ],
    "スポーツ・アウトドア": [
        ("キャンプ・登山", ("camp", "tent", "hiking", "lantern", "sleeping bag", "backpack", "outdoor", "grill")),
        ("フィットネス・トレーニング", ("fitness", "yoga", "dumbbell", "gym", "workout", "training", "exercise", "roller")),
        ("自転車・パーツ", ("bicycle", "bike", "cycling", "helmet", "pedal", "saddle")),
        ("ウェア・シューズ", ("shoe", "sneaker", "boot", "jersey", "short", "jacket", "wear", "glove")),
        ("球技・その他スポーツ", ("ball", "tennis", "golf", "baseball", "soccer", "basketball", "badminton", "fishing")),
    ],
    "食品・飲料": [
        ("コーヒー・お茶・飲料", ("coffee", "tea", "matcha", "drink", "beverage", "juice", "water", "soda")),
        ("菓子・スイーツ", ("chocolate", "candy", "cookie", "cake", "snack", "nut", "sweet", "pastry", "biscuit")),
        ("健康食品・プロテイン", ("protein", "vitamin", "supplement", "oat", "granola", "bar", "organic")),
        ("調味料・加工食品", ("oil", "sauce", "spice", "honey", "salt", "curry", "pasta", "jam", "seasoning")),
    ],
    "その他": [
        ("ペット用品", ("pet", "dog", "cat", "animal", "leash", "collar", "aquarium", "bird")),
        ("ハンドメイド", ("handmade", "craft", "crochet", "knit", "embroidery")),
        ("チケット・クーポン", ("ticket", "voucher", "gift card", "coupon")),
        ("その他", ()),
    ],
}

DEFAULT_SUBCATEGORY = {
    "ファッション": "トップス",
    "本・音楽・ゲーム": "本・参考書",
    "おもちゃ・ホビー": "キャラクターグッズ",
    "家電・スマホ・カメラ": "生活家電",
    "コスメ・美容": "スキンケア",
    "インテリア・日用品": "雑貨・小物",
    "スポーツ・アウトドア": "球技・その他スポーツ",
    "食品・飲料": "調味料・加工食品",
    "その他": "その他",
}

NG_KEYWORDS = ("tobacco", "cigarette", "vape", "alcohol", "wine", "beer", "liquor", "weapon", "gun", "ammo")

def resolve_subcategory(app_cat: str, cat_path: str, title: str) -> str:
    text = f"{cat_path} {title}".lower()
    for subcat, keywords in SUBCATEGORY_RULES[app_cat]:
        if any(kw in text for kw in keywords):
            return subcat
    return DEFAULT_SUBCATEGORY[app_cat]

def clean_text(text: str, max_len: int = 250) -> str:
    return (
        text.replace("\r", " ")
        .replace("\n", " ")
        .replace("\t", " ")
        .strip()[:max_len]
    )

def sql_escape(text: str) -> str:
    return text.replace("\\", "\\\\").replace("'", "''")

def esc(text: str, max_len: int = 250) -> str:
    return sql_escape(clean_text(text, max_len))

def make_id(prefix: str, idx: int) -> str:
    return f"01ARZ3NDEKTSV4RRFFQ9{prefix}{idx:05d}"

APP_CATEGORIES = list(DEFAULT_SUBCATEGORY.keys())
counts = {c: 0 for c in APP_CATEGORIES}

# Source: https://huggingface.co/datasets/Shopify/product-catalogue
ds = load_dataset("Shopify/product-catalogue", split="train", streaming=True)

item_rows = []
image_rows = []
pricing_lines = ["id\tcategory\tsubcategory\tquality\ttitle"]
idx = 0

random.seed(42)

for row in ds:
    if all(counts[c] >= PER_CATEGORY for c in APP_CATEGORIES):
        break

    cat_path = row.get("ground_truth_category") or ""
    parts = [p.strip() for p in cat_path.split(">") if p.strip()]
    if not parts:
        continue

    app_cat = TOP_TO_APP_CATEGORY.get(parts[0])
    if not app_cat or counts[app_cat] >= PER_CATEGORY:
        continue

    raw_title = row.get("product_title") or ""
    sub_path = " > ".join(parts[1:])
    if any(ng in (sub_path + " " + raw_title).lower() for ng in NG_KEYWORDS):
        continue

    img = row.get("product_image")
    if img is None:
        continue

    idx += 1
    counts[app_cat] += 1

    filename = f"shopify_{idx:04d}.jpg"
    dest = OUT_DIR / filename
    try:
        rgb_img = img.convert("RGB")
        rgb_img.thumbnail((640, 640))
        rgb_img.save(dest, format="JPEG", quality=80, optimize=True)
    except Exception as e:
        print(f"WARN: image {idx} failed: {e}", file=sys.stderr)
        counts[app_cat] -= 1
        idx -= 1
        continue

    item_id = make_id("I", idx)
    img_id = make_id("M", idx)
    seller_id = random.choice(SELLER_IDS)

    base_title = clean_text(raw_title or "Untitled Item", 120)
    title = sql_escape(base_title)
    desc = row.get("product_description") or ""
    brand = row.get("ground_truth_brand") or ""
    if not desc:
        desc = f"{brand} {base_title}".strip() if brand else base_title
    details = esc(desc, 500)

    subcat = resolve_subcategory(app_cat, cat_path, raw_title)

    is_used = bool(row.get("ground_truth_is_secondhand"))
    if app_cat == "食品・飲料":
        quality = "新品、未使用"
    elif is_used:
        quality = random.choice(["目立った傷や汚れなし", "やや傷や汚れあり"])
    else:
        quality = random.choice(["新品、未使用", "未使用に近い", "目立った傷や汚れなし"])

    sold_status = "sold" if random.random() < 0.22 else "available"
    img_path = f"{BASE_URL}/images/products/{filename}"

    # priceは1000で仮置きする, 後にAIで価格を変更
    item_rows.append(
        f"    ('{item_id}', '{seller_id}', '{title}', 1000, '{details}', '{app_cat}', '{subcat}', '{quality}', '{sold_status}')"
    )
    image_rows.append(f"    ('{img_id}', '{item_id}', '{img_path}', 0)")
    pricing_lines.append(f"{item_id}\t{app_cat}\t{subcat}\t{quality}\t{base_title}")

    if idx % 20 == 0:
        print(f"Progress: {idx} items saved... {counts}", file=sys.stderr)

sql_text = (
    f"-- Shopify Product Catalogue Seed ({len(item_rows)} items)\n"
    "INSERT INTO items (id, seller_id, title, price, details, category, subcategory, quality, sold_status) VALUES\n"
    + ",\n".join(item_rows)
    + "\nON DUPLICATE KEY UPDATE id = id;\n\n"
    "INSERT INTO item_images (id, item_id, image_path, display_order) VALUES\n"
    + ",\n".join(image_rows)
    + "\nON DUPLICATE KEY UPDATE image_path = VALUES(image_path);\n"
)

Path("seed_shopify.sql").write_text(sql_text, encoding="utf-8")
Path("items_for_pricing.tsv").write_text("\n".join(pricing_lines) + "\n", encoding="utf-8")
print(f"Saved {len(item_rows)} items to seed_shopify.sql and items_for_pricing.tsv", file=sys.stderr)
