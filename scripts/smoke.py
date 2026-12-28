"""Check the local Compose API. Each successful run leaves one completed task."""

import json
import sys
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen

BASE_URL = "http://127.0.0.1:8081"


def check(method, path, expected, payload=None):
    data = None if payload is None else json.dumps(payload).encode()
    request = Request(BASE_URL + path, data=data, method=method)
    if data is not None:
        request.add_header("Content-Type", "application/json")
    try:
        response = urlopen(request, timeout=5)
    except HTTPError as error:
        response = error
    with response:
        if response.status != expected:
            raise ValueError(f"{method} {path} returned {response.status}, expected {expected}")
        result = json.load(response)
    print(f"{method} {path} -> {expected}")
    return result


def main():
    check("GET", "/health", 200)
    check("GET", "/ready", 200)
    check("POST", "/tasks", 400, {"title": " "})
    title = "Verify the local stack"
    task = check("POST", "/tasks", 201, {"title": title})
    task_id = task["id"]
    if type(task_id) is not int or task_id <= 0 or task["done"] is not False:
        raise ValueError("expected a new, incomplete task with a positive ID")
    path = f"/tasks/{task_id}"
    check("PATCH", path + "/done", 200, {"done": True})
    check("PATCH", path + "/done", 409, {"done": True})
    stored = check("GET", path, 200)
    if stored != {"id": task_id, "title": title, "done": True}:
        raise ValueError("the saved task does not match the successful update")


if __name__ == "__main__":
    try:
        main()
    except (OSError, URLError, ValueError, KeyError, TypeError) as error:
        sys.exit(f"Smoke check failed: {error}")
