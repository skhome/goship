plugin "go" {
  path = "github.com/skhome/gossip"

  config = {
    id = "project"
    main = "./cmd/main.go"
    binary = "gossip"
  }
}
