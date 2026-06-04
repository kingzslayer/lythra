data "external_schema" "gorm" {
  program = [
    "sh", "-c",
    "go run -mod=mod ariga.io/atlas-provider-gorm load --path ./models/db/postgres --dialect postgres && echo && cat schema/constraints.sql",
  ]
}

env "local" {
  src = data.external_schema.gorm.url
  dev = "postgres://localhost:5432/lythra_atlas_dev?sslmode=disable&search_path=public"
  url = getenv("LYTHRA_DB_URL")
  migration {
    dir = "file://migrations/postgres"
  }
}
