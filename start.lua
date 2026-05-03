#!/usr/bin/env tarantool

-- ============================================
-- Гостиница: Запуск существующей базы данных
-- ============================================

print("🏨 Запуск сервера гостиницы...")

-- 1. Конфигурация сервера
box.cfg{
    listen = 3301,
    memtx_memory = 128 * 1024 * 1024,
    log_level = 5
}

print("✅ Сервер запущен на порту 3301")
print("")
print("📊 Текущее состояние БД:")
print("   ✔️ rooms:    " .. box.space.rooms:len() .. " записей")
print("   ✔️ guests:   " .. box.space.guests:len() .. " записей")
print("   ✔️ bookings: " .. box.space.bookings:len() .. " записей")
print("   ✔️ stays:    " .. box.space.stays:len() .. " записей")
print("")
print("💡 Для работы в консоли используйте: tarantool -i")
print("🌐 Сервер слушает порт 3301")

require('console').start()
