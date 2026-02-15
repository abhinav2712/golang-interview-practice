"""
Python client for gRPC communication with Go server.
Run: pip install grpcio grpcio-tools
Then: python -m grpc_tools.protoc -I. --python_out=. --grpc_python_out=. user.proto
"""

import grpc
import user_pb2
import user_pb2_grpc

def run():
    # Connect to Go gRPC server
    channel = grpc.insecure_channel('localhost:50051')
    stub = user_pb2_grpc.UserServiceStub(channel)

    # Create a user
    user = user_pb2.User(
        id="1",
        name="Alice",
        email="alice@example.com",
        age=25
    )
    
    response = stub.CreateUser(user)
    print(f"Created user: {response.name}")

    # Get user
    get_request = user_pb2.UserRequest(id="1")
    get_response = stub.GetUser(get_request)
    print(f"Got user: {get_response.name}, email: {get_response.email}")

    # Stream users
    stream_request = user_pb2.UserRequest(id="")
    for user in stub.StreamUsers(stream_request):
        print(f"Streamed user: {user.name}")

if __name__ == '__main__':
    run()
