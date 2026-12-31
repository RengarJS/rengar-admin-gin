package password

import "testing"

func TestPasswordHashAndFastAPICompat(t *testing.T) {
	// 来自 FastAPI sql/rengar_admin.sql 的默认管理员哈希（明文 admin@2027）
	fastapiHash := "$2b$12$hsac6xSAqR1CglUFUIxFuOWVH3KsuyvkFkS8hBnpxIVHus1w09Gai"
	if !Verify("admin@2027", fastapiHash) {
		t.Fatalf("failed to verify FastAPI bcrypt $2b$ hash")
	}
	if Verify("wrongpass", fastapiHash) {
		t.Fatalf("unexpected match for wrong password")
	}

	hashed, err := Hash("secret@123")
	if err != nil {
		t.Fatalf("Hash failed: %v", err)
	}
	if !Verify("secret@123", hashed) {
		t.Fatalf("Verify failed for generated hash")
	}
}
