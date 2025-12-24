import requests
import json

# Constants
# BASE_URL = "http://localhost:8081/api/link"
BASE_URL = "http://10.32.37.31:8080/api/link"
VALID_TOKEN = "echolark-2025"
INVALID_TOKEN = "wrong-token"

def test_put_link():
	# Test valid PUT request
	payload = {
		"links": {
			"Google": "https://google.com",
			"Bing": "https://bing.com"
		},
		"token": VALID_TOKEN,
	}
 	
	headers = {
        'Content-Type': 'application/json'
    }
	response = requests.put(BASE_URL, json=payload, headers=headers)
	result = response.json()
	print("\n=== Testing PUT with valid data ===")
	print(f"Status: {response.status_code}")
	print(f"Response: {result}")
	assert response.status_code == 200
	assert result["code"] == 0
	assert result["count"] == 2

	# Test invalid token
	invalid_token_data = {
		"token": INVALID_TOKEN,
		"links": {
			"Google": "https://google.com"
		}
	}
	response = requests.put(BASE_URL, json=invalid_token_data, headers=headers)
	result = response.json()
	print("\n=== Testing PUT with invalid token ===")
	print(f"Status: {response.status_code}")
	print(f"Response: {result}")
	assert response.status_code == 200
	assert result["code"] == 401

	# Test invalid format
	invalid_format_data = "invalid json"
	response = requests.put(BASE_URL, data=invalid_format_data, headers=headers)
	result = response.json()
	print("\n=== Testing PUT with invalid format ===")
	print(f"Status: {response.status_code}")
	print(f"Response: {result}")
	assert response.status_code == 200
	assert result["code"] == 400

def test_delete_link():
	# Test valid DELETE request
	valid_data = {
		"token": VALID_TOKEN,
		"links": {
			"Google": "",
			"Bing": ""
		}
	}
	headers = {
        'Content-Type': 'application/json'
    }

	response = requests.delete(BASE_URL, json=valid_data,headers=headers)
	result = response.json()
	print("\n=== Testing DELETE with valid data ===")
	print(f"Status: {response.status_code}")
	print(f"Response: {result}")
	assert response.status_code == 200
	assert result["code"] == 200
	assert result["count"] == 2

	# Test invalid token
	invalid_token_data = {
		"token": INVALID_TOKEN,
		"links": {
			"Google": ""
		}
	}
	response = requests.delete(BASE_URL, json=invalid_token_data,headers=headers)
	result = response.json()
	print("\n=== Testing DELETE with invalid token ===")
	print(f"Status: {response.status_code}")
	print(f"Response: {result}")
	assert response.status_code == 200
	assert result["code"] == 401

	# Test invalid format
	invalid_format_data = "invalid json"
	response = requests.delete(BASE_URL, data=invalid_format_data,headers=headers)
	result = response.json()
	print("\n=== Testing DELETE with invalid format ===")
	print(f"Status: {response.status_code}")
	print(f"Response: {result}")
	assert response.status_code == 200
	assert result["code"] == 400

if __name__ == "__main__":
	print("Starting API tests...")
	try:
		test_put_link()
		test_delete_link()
		print("\nAll tests passed successfully! ✅")
	except AssertionError as e:
		print(f"\nTest failed! ❌\nError: {e}")
	except requests.exceptions.ConnectionError:
		print("\nError: Could not connect to server. Make sure the server is running on localhost:8080")