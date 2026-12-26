resource "storage_bucket" "backups" {
  name = "payment-backups"

  encryption {
    algorithm = "AES256"
  }
}
