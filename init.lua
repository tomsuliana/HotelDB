#!/usr/bin/env tarantool

-- ============================================
-- Очистка существующих таблиц (если есть)
-- ============================================
-- 1. Конфигурация сервера
box.cfg{
    listen = 3301,
    memtx_memory = 128 * 1024 * 1024,  -- 128 MB
    log_level = 5
}

print("🧹 Очистка старых данных...")

-- Удаляем таблицы, если они существуют
pcall(function() box.space.stays:drop() end)
pcall(function() box.space.bookings:drop() end)
pcall(function() box.space.guests:drop() end)
pcall(function() box.space.rooms:drop() end)

print("✅ Очистка завершена")

-- ============================================
-- Гостиница: Информационная система управления
-- Скрипт создания базы данных Tarantool
-- ============================================

print("🏨 Запуск создания базы данных гостиницы...")

-- ============================================
-- 2. Создание таблицы rooms (Номера)
-- ============================================
print("📋 Создание таблицы rooms...")

local rooms = box.schema.space.create('rooms', {
    if_not_exists = true,
    format = {
        {name = 'id', type = 'unsigned'},
        {name = 'number', type = 'string'},
        {name = 'type', type = 'string'},
        {name = 'floor', type = 'unsigned'},
        {name = 'area_sqm', type = 'number'},
        {name = 'capacity', type = 'unsigned'},
        {name = 'bed_type', type = 'string'},
        {name = 'has_bathroom', type = 'boolean'},
        {name = 'view_type', type = 'string'},
        {name = 'price_per_night', type = 'number'},
        {name = 'status', type = 'string'},
        {name = 'notes', type = 'string'},
        {name = 'created_at', type = 'string'},
        {name = 'updated_at', type = 'string'}
    }
})

box.schema.sequence.create('rooms_seq', { if_not_exists = true })
-- Первичный индекс по id
rooms:create_index('primary', {
    type = 'tree',
    parts = {'id'},
    if_not_exists = true
})

-- Уникальный индекс по номеру комнаты
rooms:create_index('number_index', {
    type = 'tree',
    parts = {'number'},
    unique = true,
    if_not_exists = true
})

-- Индекс для поиска по статусу (часто используется)
rooms:create_index('status_index', {
    type = 'tree',
    parts = {'status'},
    unique = false,
    if_not_exists = true
})

-- Индекс для поиска по типу номера
rooms:create_index('type_index', {
    type = 'tree',
    parts = {'type'},
    unique = false,
    if_not_exists = true
})

print("✅ Таблица rooms создана")

-- ============================================
-- 3. Создание таблицы guests (Гости)
-- ============================================
print("📋 Создание таблицы guests...")

local guests = box.schema.space.create('guests', {
    if_not_exists = true,
    format = {
        {name = 'id', type = 'unsigned'},
        {name = 'last_name', type = 'string'},
        {name = 'first_name', type = 'string'},
        {name = 'middle_name', type = 'string'},
        {name = 'passport_series', type = 'string'},
        {name = 'passport_number', type = 'string'},
        {name = 'passport_issued_by', type = 'string'},
        {name = 'passport_date', type = 'string'},
        {name = 'birth_date', type = 'string'},
        {name = 'phone', type = 'string'},
        {name = 'email', type = 'string'},
        {name = 'city', type = 'string'},
        {name = 'address', type = 'string'},
        {name = 'notes', type = 'string'},
        {name = 'created_at', type = 'string'}
    }
})

box.schema.sequence.create('guests_seq', { if_not_exists = true })
guests:create_index('primary', {
    type = 'tree',
    parts = {'id'},
    if_not_exists = true
})

-- Уникальный индекс по паспорту (серия + номер)
guests:create_index('passport_index', {
    type = 'tree',
    parts = {'passport_series', 'passport_number'},
    unique = true,
    if_not_exists = true
})

-- Индекс для поиска по фамилии
guests:create_index('last_name_index', {
    type = 'tree',
    parts = {'last_name'},
    unique = false,
    if_not_exists = true
})

-- Индекс для поиска по телефону
guests:create_index('phone_index', {
    type = 'tree',
    parts = {'phone'},
    unique = false,
    if_not_exists = true
})

print("✅ Таблица guests создана")

-- ============================================
-- 4. Создание таблицы bookings (Бронирования)
-- ============================================
print("📋 Создание таблицы bookings...")

local bookings = box.schema.space.create('bookings', {
    if_not_exists = true,
    format = {
        {name = 'id', type = 'unsigned'},
        {name = 'guest_id', type = 'unsigned'},
        {name = 'room_id', type = 'unsigned'},
        {name = 'booking_number', type = 'string'},
        {name = 'check_in_date', type = 'string'},
        {name = 'check_out_date', type = 'string'},
        {name = 'adults_count', type = 'unsigned'},
        {name = 'children_count', type = 'unsigned'},
        {name = 'total_nights', type = 'unsigned'},
        {name = 'base_price', type = 'number'},
        {name = 'discount_percent', type = 'number'},
        {name = 'discount_reason', type = 'string'},
        {name = 'final_price', type = 'number'},
        {name = 'status', type = 'string'},
        {name = 'payment_status', type = 'string'},
        {name = 'payment_method', type = 'string'},
        {name = 'booking_source', type = 'string'},
        {name = 'comment', type = 'string'},
        {name = 'created_at', type = 'string'},
        {name = 'expires_at', type = 'string'}
    }
})

box.schema.sequence.create('bookings_seq', { if_not_exists = true })
bookings:create_index('primary', {
    type = 'tree',
    parts = {'id'},
    if_not_exists = true
})

-- Уникальный индекс по номеру бронирования
bookings:create_index('booking_number_index', {
    type = 'tree',
    parts = {'booking_number'},
    unique = true,
    if_not_exists = true
})

-- Индекс для поиска по гостю
bookings:create_index('guest_id_index', {
    type = 'tree',
    parts = {'guest_id'},
    unique = false,
    if_not_exists = true
})

-- Индекс для поиска по номеру
bookings:create_index('room_id_index', {
    type = 'tree',
    parts = {'room_id'},
    unique = false,
    if_not_exists = true
})

-- Индекс для поиска по датам (важно для проверки пересечений)
bookings:create_index('date_index', {
    type = 'tree',
    parts = {'room_id', 'check_in_date', 'check_out_date'},
    unique = false,
    if_not_exists = true
})

-- Индекс по статусу
bookings:create_index('status_index', {
    type = 'tree',
    parts = {'status'},
    unique = false,
    if_not_exists = true
})

print("✅ Таблица bookings создана")

-- ============================================
-- 5. Создание таблицы stays (Проживания)
-- ============================================
print("📋 Создание таблицы stays...")

local stays = box.schema.space.create('stays', {
    if_not_exists = true,
    format = {
        {name = 'id', type = 'unsigned'},
        {name = 'booking_id', type = 'unsigned'},
        {name = 'actual_check_in', type = 'string'},
        {name = 'actual_check_out', type = 'string'},
        {name = 'additional_services', type = 'string'},
        {name = 'additional_services_cost', type = 'number'},
        {name = 'final_total', type = 'number'},
        {name = 'staff_notes', type = 'string'}
    }
})

box.schema.sequence.create('stays_seq', { if_not_exists = true })
stays:create_index('primary', {
    type = 'tree',
    parts = {'id'},
    if_not_exists = true
})

-- Уникальный индекс по booking_id (один к одному)
stays:create_index('booking_id_index', {
    type = 'tree',
    parts = {'booking_id'},
    unique = true,
    if_not_exists = true
})

print("✅ Таблица stays создана")

-- ============================================
-- 6. Создание хранимых процедур (триггеров)
-- ============================================

print("🔧 Создание хранимых процедур...")

-- Функция для автоматического обновления updated_at в rooms
box.schema.func.create('update_room_timestamp', {
    body = [[
        function(room)
            local now = os.date('%Y-%m-%d %H:%M:%S')
            return box.space.rooms:update(room.id, {{'=', 13, now}})
        end
    ]],
    if_not_exists = true
})

-- Функция генерации номера бронирования
box.schema.func.create('generate_booking_number', {
    body = [[
        function()
            local date = os.date('%Y%m%d')
            local count = box.space.bookings:len() + 1
            return string.format('B-%s-%06d', date, count)
        end
    ]],
    if_not_exists = true
})

-- Функция расчета количества ночей
box.schema.func.create('calculate_nights', {
    body = [[
        function(check_in, check_out)
            local pattern = '(%d+)-(%d+)-(%d+)'
            local y1, m1, d1 = check_in:match(pattern)
            local y2, m2, d2 = check_out:match(pattern)
            
            local t1 = os.time({year=y1, month=m1, day=d1})
            local t2 = os.time({year=y2, month=m2, day=d2})
            
            return math.floor((t2 - t1) / 86400)
        end
    ]],
    if_not_exists = true
})

-- Функция расчета финальной цены
box.schema.func.create('calculate_final_price', {
    body = [[
        function(base_price, discount_percent)
            return base_price * (100 - discount_percent) / 100
        end
    ]],
    if_not_exists = true
})

print("✅ Хранимые процедуры созданы")

-- ============================================
-- 7. Триггер для проверки пересечения дат (before_replace)
-- ============================================

-- ВНИМАНИЕ: В Tarantool триггеры на before_replace нужно создавать
-- через box.space.имя:before_replace()

-- Пример триггера для bookings (будет добавлен в коде)
print("💡 Триггеры будут добавлены в коде приложения")

-- ============================================
-- 8. Права доступа
-- ============================================
print("🔐 Настройка прав доступа...")

-- Функция безопасной выдачи прав
local function grant_safe(user, priv, obj_type, obj_name)
    local ok, err = pcall(function()
        box.schema.user.grant(user, priv, obj_type, obj_name)
    end)
    if not ok then
        print("   ⚠️ Уже есть: " .. user .. " -> " .. priv .. " на " .. obj_name)
    end
end

grant_safe('guest', 'read', 'space', 'rooms')
grant_safe('guest', 'write', 'space', 'rooms')
grant_safe('guest', 'read', 'space', 'guests')
grant_safe('guest', 'write', 'space', 'guests')
grant_safe('guest', 'read', 'space', 'bookings')
grant_safe('guest', 'write', 'space', 'bookings')
grant_safe('guest', 'read', 'space', 'stays')
grant_safe('guest', 'write', 'space', 'stays')

grant_safe('guest', 'execute', 'universe', '')

-- Права на выполнение хранимых функций
grant_safe('guest', 'execute', 'function', 'update_room_timestamp')
grant_safe('guest', 'execute', 'function', 'generate_booking_number')
grant_safe('guest', 'execute', 'function', 'calculate_nights')
grant_safe('guest', 'execute', 'function', 'calculate_final_price')

print("✅ Права доступа настроены")

-- ============================================
-- 9. Тестовые данные
-- ============================================

-- Добавляем тестовые номера
print("📝 Добавление тестовых данных...")

local now = os.date('%Y-%m-%d %H:%M:%S')

-- Номера (notes = '' вместо nil)
box.space.rooms:insert{1, '101', 'Стандарт', 1, 18.5, 2, '2 отдельных', true, 'двор', 3500.00, 'свободен', '', now, now}
box.space.rooms:insert{2, '102', 'Стандарт', 1, 18.5, 2, '1 двуспальная', true, 'двор', 3500.00, 'свободен', '', now, now}
box.space.rooms:insert{3, '201', 'Полулюкс', 2, 25.0, 3, '1 двуспальная', true, 'парк', 5500.00, 'свободен', '', now, now}
box.space.rooms:insert{4, '202', 'Люкс', 2, 32.0, 4, '2 двуспальные', true, 'парк', 8500.00, 'занят', '', now, now}
box.space.rooms:insert{5, '301', 'Президентский', 3, 55.0, 6, '2 двуспальные', true, 'море', 15000.00, 'свободен', '', now, now}

-- Гости (notes = '' вместо nil)
local guest1_id = box.sequence.guests_seq:next()
box.space.guests:insert{guest1_id, 'Иванов', 'Иван', 'Петрович', '1234', '567890', 'ОВД г. Москвы', '2020-01-15', '1985-06-10', '+7-999-123-45-67', 'ivan@mail.ru', 'Москва', 'ул. Тверская, д.10', '', now}

local guest2_id = box.sequence.guests_seq:next()
box.space.guests:insert{guest2_id, 'Петрова', 'Анна', 'Сергеевна', '5678', '123456', 'ОВД г. Санкт-Петербурга', '2019-05-20', '1990-11-25', '+7-912-345-67-89', 'anna@mail.ru', 'СПб', 'Невский пр., д.25', '', now}

print("✅ Тестовые данные добавлены")

-- ============================================
-- 10. Запуск консоли для интерактивной работы
-- ============================================
print("")
print("🎉 База данных гостиницы успешно создана!")
print("   ✔️ rooms:    " .. box.space.rooms:len() .. " записей")
print("   ✔️ guests:   " .. box.space.guests:len() .. " записей")
print("   ✔️ bookings: " .. box.space.bookings:len() .. " записей")
print("   ✔️ stays:    " .. box.space.stays:len() .. " записей")
print("")
print("🌐 Сервер запущен на порту 3301")
print("💡 Для подключения используйте: tt connect 3301")
print("")

require('console').start()