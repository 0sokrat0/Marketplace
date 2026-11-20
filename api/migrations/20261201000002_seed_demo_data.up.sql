INSERT INTO Role (name) VALUES ('Администратор'), ('Пользователь');

INSERT INTO OrderStatus (name) VALUES
    ('Оформлен'), ('В обработке'), ('Передан в доставку'), ('Готов к выдаче'), ('Получен'), ('Отменён');

INSERT INTO DeliveryMethod (name) VALUES ('Доставка'), ('Самовывоз');

INSERT INTO User (login, passwordHash, roleId) VALUES
    ('admin', '100000.BJQ4UGNLAAkKCqivzQpRGg==.hF1nCheSpIipS92fk7A+2fDF1SoaKTicxcT7CpXixmI=', 1),
    ('user', '100000.ZQb1SnjVPD8/dfch8XwP8Q==.Vo+xr+h87HaqBWREl6ODeyczyZosFCfKrS9QCg8CYx8=', 2);

INSERT INTO Category (name) VALUES ('Канцелярия'), ('Для дома'), ('Электроника'), ('Спорт и отдых');

INSERT INTO Product (name, description, price, imageFileName, categoryId, stock, packSize, isAvailable) VALUES
    ('Ручки гелевые, набор', 'Десять гелевых ручек синего цвета', 120, 'pens.png', 1, 200, 10, 1),
    ('Блокнот А5', 'Блокнот в клетку, 80 листов', 85, 'notebook.png', 1, 150, NULL, 1),
    ('Маркеры текстовые', 'Четыре цвета, скошенный наконечник', 260, 'markers.png', 1, 80, 4, 1),
    ('Рюкзак городской', 'Вместительный рюкзак с отделением для ноутбука', 1890, 'backpack.png', 4, 15, NULL, 1),
    ('Кружка керамическая', 'Кружка объемом 350 мл', 350, 'mug.png', 2, 60, NULL, 1),
    ('Набор полотенец', 'Три махровых полотенца', 790, 'towels.png', 2, 25, 3, 1),
    ('Светильник настольный', 'Светодиодный светильник с регулировкой яркости', 1250, 'lamp.png', 2, 12, NULL, 1),
    ('Наушники проводные', 'Накладные наушники с микрофоном', 540, 'headphones.png', 3, 40, NULL, 1),
    ('Кабель USB-C', 'Зарядный кабель длиной 1,5 м', 310, 'cable.png', 3, 100, NULL, 1),
    ('Портативная колонка', 'Беспроводная колонка, 12 часов работы', 2490, 'speaker.png', 3, 8, NULL, 1),
    ('Мяч футбольный', 'Мяч размера 5 для газона и зала', 990, 'ball.png', 4, 20, NULL, 1),
    ('Коврик для йоги', 'Нескользящий коврик 183 на 61 см', 1150, 'yoga.png', 4, 0, NULL, 1),
    ('Скакалка', 'Скоростная скакалка со счетчиком', 270, 'rope.png', 4, 35, NULL, 0);

INSERT INTO PickupPoint (name, address) VALUES
    ('ПВЗ Тверская', 'Москва, Тверская ул., 12'),
    ('ПВЗ Академическая', 'Москва, ул. Профсоюзная, 3'),
    ('ПВЗ Сокольники', 'Москва, Русаковская ул., 18');
