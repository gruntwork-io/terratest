output "million" {
  value = 1000000
}

output "big" {
  value = 9007199254740993
}

output "list" {
  value = [1000000, 9007199254740993, 1.5]
}

output "map" {
  value = {
    million = 1000000
    big     = 9007199254740993
  }
}

output "object" {
  value = {
    id = 9007199254740993
  }
}
