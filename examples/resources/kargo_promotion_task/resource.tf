resource "kargo_promotion_task" "checkout" {
  project = kargo_project.example.name
  name    = "checkout"
  spec    = <<-JSON
    {
      "steps": [{
        "uses": "git-clone",
        "config": {
          "repoURL": "https://github.com/example/app.git",
          "checkout": [{"branch": "main", "path": "./src"}]
        }
      }]
    }
  JSON
}
