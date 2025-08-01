import requests


def main():

    url = "https://minnesider.no"

    res = requests.get(url)
    status_code = res.status_code

    print(status_code)


if __name__ == "__main__":
    main()
