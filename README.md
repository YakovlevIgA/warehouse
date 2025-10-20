WarehouseControl — CRUD склада с историей и ролями
Любой склад — это не просто список товаров. Это движущаяся система, где кто-то добавляет, кто-то списывает, кто-то правит остатки, и важно понимать кто, что, когда и зачем сделал. Кроме того, не все сотрудники должны иметь одинаковые права: кладовщик может редактировать, менеджер — только смотреть, а аудитор — видеть историю.
В этом задании вы создадите мини-систему для учёта товаров на складе: с базовыми CRUD-операциями, логированием всех изменений и ролевой моделью доступа. Это типичный пример корпоративного backend-сервиса, каких много в логистике, производстве и торговле.
Но его реализация намерено должны быть сделана на антипаттерне - триггерах внутри СУБД. Это нужно чтобы вы поняли что это такое и больше никогда не предлагали их делать в реальных проектах.

Требования
Сервис должен поддерживать:

CRUD-операции инвентаря;
– POST /items
– GET /items
– PUT /items/{id}
– DELETE /items/{id}

историю изменений данных (кто, когда, что изменил);
роли пользователей. Например: admin — полный доступ; manager — может смотреть и редактировать; viewer — только просмотр;
разграничение прав доступа по ролям;
для сохранения истории используйте механизм триггеров в базе (например, PostgreSQL);
авторизацию через JWT: роль должна передаваться в токене и проверяться при каждом запросе;

Добавьте простой интерфейс, где можно:
войти от имени пользователя с определённой ролью (через выпадающий список, например);
просматривать список товаров;
редактировать/удалять/добавлять товар (если есть права);
просматривать историю изменений по каждому товару в таблице.

Дополнительно (будет плюсом):
возможность просмотра отличий между версиями товара.

Запуск:
docker-compose up --build (если один из сервисов не поднимется, можно в docker вручную поднять сначала auth, затем warehouse)
docker-compose down -v (если в БД остались данные и сервисы не поднимаются)

Ручные тесты в POSTMAN:
1. POST http://localhost:8080/v1/register
    {
   "username": "testuser1234",
   "password": "Igor123456",
   "email": "test123@mail.com",
   "role": "admin"
   }
2. POST http://localhost:8080/v1/login
   {
   "username": "testuser1234",
   "password": "Igor123456"
   }
3. POST http://localhost:8080/v1/items
   {
   "name": "Смартфон",
   "description": "iPhone 15",
   "quantity": 10
   }
===== Передаем ранее выданный access-tocken ===== (bearer-author)
4. PUT http://localhost:8080/v1/items/1
   {
   "name": "Ноутбук Lenovo X1",
   "description": "ThinkPad X1 Carbon Gen 11 — обновлён",
   "quantity": 15
   }
   ===== Передаем ранее выданный access-tocken ===== (bearer-author)
5. GET http://localhost:8080/v1/items
   ===== Передаем ранее выданный access-tocken ===== (bearer-author)
6. DELETE http://localhost:8080/v1/items/1
===== Передаем ранее выданный access-tocken ===== (bearer-author)
7. GET http://localhost:8080/v1/items/1/history
   ===== Передаем ранее выданный access-tocken ===== (bearer-author)
8. POST http://localhost:8080/v1/refresh
{
   "access_token": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NjA5MDMyMzUsIm5hbWUiOiJ0ZXN0dXNlcjEyMzQiLCJyb2xlIjoiYWRtaW4iLCJ1c2VySWQiOjF9.fvIGyounNdTG19WsjLsIw4oFbu3wryCXDnq0NWyRENb10TtSmAtKQbLBIykVIk_sJ0Mu4on7eJzSmpp7DBiwc0CHS1zy2wDfQmSG8284ytynUn1PQRS78NYte9ajHrnNM2r5PA2nmP0Sw6m4FcR338EPZup2nxjwnJ2vgDf60_dU6wvbjnnXN2odmTJKb2ULOvEAwQzB2iQyfVYkAuYxZPIvUOlQX_imuOW_oyobWc4vQ-esskLyq3RiYPxTgsGespmzwCw-Gw0D5t3mnrlNvD-ySAgdfO0VWgQl5Ya3UL1mTyAAs9NxIJFzDDjBaeLCtxSjYKQRSPB6M7FoTBdW8g",
   "refresh_token": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NjA5MDU5MzUsIm5hbWUiOiJ0ZXN0dXNlcjEyMzQiLCJyb2xlIjoiYWRtaW4iLCJ1c2VySWQiOjF9.gNYh8g8ha8ZfU8ezxYkZ07mwI4cuy8AqVklvKH0Mre7Bhkoxw1MLnvc-2COajC9eUs1hrWzFt-ZG52VQiWw1m8AR2_2kWUvwHLFCo9wA5qXbRYDbpBRZ9c24UxaZ2oqeCmQ5xG-d1OTqxMwr3d8jczdi0TW4ibVaS-JX6dt0jKg6dsXtjr-zTEclsbKtplqb6hN-pOeojHF1dEVN2WHfWstos4A7ZPlGgsz73uncm7M5o6Oj__MoA1lN68ZCv9SPSLKjWiHBoZNyxPDmb9yWpO-mO1WHPBmIn8zkY3N-h8XsAf2GZukLoClOITCDryYlK8N-LNDyZ7IDv26dWCAhWQ"
   }
  == в дальнейшем - лучше убрать access_token из запроса == 