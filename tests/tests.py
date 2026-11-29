import time
import uuid

import pytest
import requests

BASE_URL = "http://127.0.0.1:8000"


def create_user_data():
    return {
        "username": f"user_{uuid.uuid4()}",
        "password": "password228",
    }


def test_register_user():
    register_user(create_user_data())


def register_user(user_data):
    response = requests.post(
        f"{BASE_URL}/register",
        json=user_data,
        timeout=10
    )
    assert response.status_code == 201, response.text
    token = response.json().get("token")
    assert token
    return token


def test_login_user():
    user_data = create_user_data()
    token = register_user(user_data)
    response = requests.post(
        f"{BASE_URL}/login",
        json=user_data,
        headers=make_header(token),
    )
    assert response.status_code == 200, response.text
    assert response.json().get("token")


def test_create_task():
    token = register_user(create_user_data())
    create_task(token)


def create_task(token):
    response = requests.post(
        f"{BASE_URL}/task",
        json={"translator": "translator", "code": "code"},
        headers=make_header(token),
    )
    assert response.status_code == 201, response.text
    data = response.json()
    assert "task_id" in data
    return data["task_id"]


def test_task_status_and_result():
    token = register_user(create_user_data())
    task_id = create_task(token)

    status_url = f"{BASE_URL}/status/{task_id}"
    result_url = f"{BASE_URL}/result/{task_id}"

    for _ in range(30):
        response = requests.get(status_url, headers=make_header(token))
        assert response.status_code == 200
        data = response.json()
        assert "status" in data

        if data["status"] == "ready":
            break

        assert data["status"] == "in_progress", f"undefined status: {data['status']}!"
        time.sleep(1)

    response = requests.get(result_url, headers=make_header(token))
    assert response.status_code == 200
    data = response.json()
    assert "result" in data


def test_task_not_found():
    token = register_user(create_user_data())

    invalid_task_id = str(uuid.uuid4())
    status_url = f"{BASE_URL}/status/{invalid_task_id}"
    result_url = f"{BASE_URL}/result/{invalid_task_id}"

    response = requests.get(status_url, headers=make_header(token))
    assert response.status_code == 404

    response = requests.get(result_url, headers=make_header(token))
    assert response.status_code == 404


def test_without_auth():
    invalid_task_id = str(uuid.uuid4())

    for url in [
        f"{BASE_URL}/status/{invalid_task_id}",
        f"{BASE_URL}/result/{invalid_task_id}",
    ]:
        response = requests.get(url, headers=make_header("token"))
        assert response.status_code == 401


def make_header(token):
    return {"Authorization": f"Bearer {token}"}
