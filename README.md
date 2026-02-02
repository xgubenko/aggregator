Установка ollama: brew install ollama
Запуск ollama: ollama serve
Загрузка легковесной модели: ollama pull mistral
Проверка загрузки: ollama list
Запуск модели ollama run mistral

Перезапуск модели:
pkill ollama
ollama serve

Пример запроса к модели

curl http://localhost:11434/api/generate \
  -H "Content-Type: application/json" \
  -d '{
    "model": "mistral",
    "prompt": "Суммаризируй новости за час:\n• ...",
    "stream": false
  }'


Запуск бота: go run main