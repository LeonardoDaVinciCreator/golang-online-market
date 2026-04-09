golang app

команды вносить:
C:/Program Files/Git/bin/bash.exe
расположение: 
cd "D:/1Education/Git Hub/golang-online-market"

curl http://localhost:8080/users все пользователи
curl -X DELETE http://localhost:8080/users/1 удалить пользователя
curl http://localhost:8080/users/1 получить пользователя


создание админа

curl -X POST http://localhost:8081/users/register -H "Content-Type: application/json" -d '{"login": "admin_new", "full_name": "New Admin", "email": "admin_new@market.com", "password": "admin123"}'

docker exec -i postgres psql -U postgres -d market -c "UPDATE users SET role_id = (SELECT id FROM roles WHERE name = 'admin') WHERE login = 'admin_new';"

Вход под админом

curl -X POST http://localhost:8081/users/login -H "Content-Type: application/json" -d '{"login": "admin_new", "password": "admin123"}' -c cookies_admin.txt

Пример создания пользователя

curl -X POST http://localhost:8081/users/register -H "Content-Type: application/json" -d '{"login": "user3", "full_name": "User Three", "email": "user3@test.com", "password": "user123"}'