resource "random_password" "master" {
  length  = 32
  special = false
}

resource "aws_db_subnet_group" "this" {
  name        = "${var.name}-db"
  description = "Subredes privadas para PostgreSQL de ${var.name}"
  subnet_ids  = var.private_subnet_ids

  tags = {
    Name = "${var.name}-db"
  }
}

resource "aws_db_instance" "this" {
  identifier = "${var.name}-postgres"

  engine         = "postgres"
  engine_version = var.engine_version
  instance_class = var.instance_class

  allocated_storage = var.allocated_storage
  storage_type      = var.storage_type
  storage_encrypted = true

  db_name  = var.db_name
  username = var.master_username
  password = random_password.master.result
  port     = 5432

  db_subnet_group_name   = aws_db_subnet_group.this.name
  vpc_security_group_ids = [var.rds_security_group_id]
  publicly_accessible    = false
  multi_az               = var.multi_az

  backup_retention_period    = var.backup_retention_period
  deletion_protection        = var.deletion_protection
  skip_final_snapshot        = var.skip_final_snapshot
  final_snapshot_identifier  = var.skip_final_snapshot ? null : "${var.name}-final"
  apply_immediately          = var.apply_immediately
  auto_minor_version_upgrade = true
  copy_tags_to_snapshot      = true

  enabled_cloudwatch_logs_exports = ["postgresql", "upgrade"]

  tags = {
    Name = "${var.name}-postgres"
  }
}

resource "aws_secretsmanager_secret" "database_url" {
  name                    = "${var.name}-database-url"
  description             = "DATABASE_URL de PostgreSQL para ${var.name}"
  recovery_window_in_days = var.secret_recovery_window_days

  tags = {
    Name = "${var.name}-database-url"
  }
}

resource "aws_secretsmanager_secret_version" "database_url" {
  secret_id = aws_secretsmanager_secret.database_url.id
  secret_string = join(" ", [
    "host=${aws_db_instance.this.address}",
    "port=${aws_db_instance.this.port}",
    "user=${var.master_username}",
    "password=${random_password.master.result}",
    "dbname=${var.db_name}",
    "sslmode=${var.sslmode}",
  ])
}
