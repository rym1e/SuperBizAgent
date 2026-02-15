import requests
import json

# 测试服务健康检查
try:
    response = requests.get("http://localhost:8001/")
    print(f"Health check: {response.status_code}")
    print(f"Response: {response.text}")
except Exception as e:
    print(f"Health check failed: {e}")

# 如果有测试PDF文件，可以取消下面的注释来测试转换功能
"""
# 测试PDF转换（需要有一个测试PDF文件）
try:
    with open("test.pdf", "rb") as f:
        files = {"file": f}
        response = requests.post("http://localhost:8001/convert", files=files)
        print(f"Conversion status: {response.status_code}")
        if response.status_code == 200:
            result = response.json()
            print(f"Converted markdown length: {len(result['markdown'])}")
            print("First 200 characters:")
            print(result['markdown'][:200])
        else:
            print(f"Error: {response.text}")
except FileNotFoundError:
    print("test.pdf not found, skipping conversion test")
except Exception as e:
    print(f"Conversion test failed: {e}")
"""