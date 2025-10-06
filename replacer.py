import sys

# список файлов для обработки
FILES = [
    "./internal/app/ds/consts.go", "./internal/app/ds/ElectrCard.go", "./internal/app/ds/ElectrCardsToOrders.go",
    "./internal/app/ds/Order.go", "./internal/app/ds/Users.go", "./internal/app/dsn/dsn.go",
    "./internal/app/handler/handler.go", "./internal/app/repository/repository.go", "./internal/app/repository/order.go",
    "./internal/app/pkg/app.go",
    "./resources/styles/cards.css",
    "./resources/styles/main.css", "./resources/styles/order.css", "./templates/electrolysisMainPage.html",
    "./templates/electrolysis_card.html", "./templates/order.html"
]

def main():
    if len(sys.argv) != 3:
        print(f"Использование: {sys.argv[0]} <что_меняем> <на_что_меняем>")
        sys.exit(1)

    old, new = sys.argv[1], sys.argv[2]

    for path in FILES:
        try:
            with open(path, "r") as f:
                content = f.read()
            new_content = content.replace(old, new)
            if new_content != content:
                with open(path, "w") as f:
                    f.write(new_content)
                print(f"[OK] Обновлён файл: {path}")
            else:
                print(f"[..] Без изменений: {path}")
        except FileNotFoundError:
            print(f"[!!] Файл не найден: {path}")

if __name__ == "__main__":
    main()
