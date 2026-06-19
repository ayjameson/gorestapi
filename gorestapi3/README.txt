CRUD test commands for menu api

# CREATE - Add a new menu item
curl -X POST http://localhost:1010/menu -H "Content-Type: application/json" -d "{\"id\": 4, \"item\": \"Pasta\", \"price\": 7.99}"

# READ - Get all menu items
curl http://localhost:1010/menu

# READ - Get specific menu item by ID
curl http://localhost:1010/menu/1

# UPDATE - Change price of menu item (ID 1)
curl -X PUT http://localhost:1010/menu/1 -H "Content-Type: application/json" -d "{\"price\": 6.99}"

# DELETE - Delete menu item (ID 1)
curl -X DELETE http://localhost:1010/menu/1

Powershell Equivelants

# CREATE - Add a new menu item
$body = @{id = 4; item = "Pasta"; price = 7.99} | ConvertTo-Json
Invoke-WebRequest -UseBasicParsing -Uri "http://localhost:1010/menu" -Method POST -ContentType "application/json" -Body $body

# READ - Get all menu items
Invoke-WebRequest -UseBasicParsing -Uri "http://localhost:1010/menu" -Method GET

# READ - Get specific menu item by ID
Invoke-WebRequest -UseBasicParsing -Uri "http://localhost:1010/menu/1" -Method GET

# UPDATE - Change price of menu item (ID 1)
$body = @{price = 6.99} | ConvertTo-Json
Invoke-WebRequest -UseBasicParsing -Uri "http://localhost:1010/menu/1" -Method PUT -ContentType "application/json" -Body $body

# DELETE - Delete menu item (ID 1)
Invoke-WebRequest -UseBasicParsing -Uri "http://localhost:1010/menu/1" -Method DELETE