from Crypto.Cipher import AES
from Crypto.Random import get_random_bytes
import os

# Encryption
def encrypt_gcm(key, plaintext, associated_data=None):
    # Generate random 96-bit nonce
    nonce = get_random_bytes(12)
    
    # Create cipher
    cipher = AES.new(key, AES.MODE_GCM, nonce=nonce)
    
    # Add associated data (authenticated but not encrypted)
    if associated_data:
        cipher.update(associated_data)
    
    # Encrypt and get tag
    ciphertext, tag = cipher.encrypt_and_digest(plaintext)
    
    # Return nonce + ciphertext + tag
    return nonce + ciphertext + tag

# Decryption
def decrypt_gcm(key, data, associated_data=None):
    # Split data
    nonce = data[:12]
    ciphertext = data[12:-16]
    tag = data[-16:]
    
    # Create cipher
    cipher = AES.new(key, AES.MODE_GCM, nonce=nonce)
    
    # Add associated data
    if associated_data:
        cipher.update(associated_data)
    
    # Decrypt and verify
    try:
        plaintext = cipher.decrypt_and_verify(ciphertext, tag)
        return plaintext
    except ValueError:
        # Tag verification failed
        return None

if __name__ == "__main__":
    # Usage
    key = get_random_bytes(32)  # 256-bit key
    plaintext = input("Enter the message to encrypt: ").encode()
    aad = input("Enter the associated data: ").encode()

    encrypted = encrypt_gcm(key, plaintext, aad)
    decrypted = decrypt_gcm(key, encrypted, aad)

    print(f"Key of length: {len(key)} : {key}")
    print(f"Plaintext of length: {len(plaintext)} : {plaintext}")
    print(f"Associated Data of length: {len(aad)} : {aad}")
    print(f"Encrypted of length: {len(encrypted)} : {encrypted}")    
    print(f"Decrypted of length: {len(decrypted)} : {decrypted}")