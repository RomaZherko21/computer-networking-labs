const express = require('express');
const path = require('path');
const app = express();
const PORT = 3000;
const HOST = '127.0.0.1'; // Используем IP вместо localhost

// Middleware для парсинга JSON
app.use(express.json());

// Middleware для статических файлов
app.use(express.static(path.join(__dirname, 'public')));

// Главная страница
app.get('/', (req, res) => {
    // Устанавливаем cookies
    res.setHeader('Set-Cookie', [
        // Без HttpOnly
        'yummy_cookie=choco; Secure; SameSite=None',
        'tasty_cookie=strawberry; Secure; SameSite=None'

        // C HttpOnly
        // 'yummy_cookie=choco; Secure; HttpOnly; SameSite=None',
        // 'tasty_cookie=strawberry; Secure; HttpOnly; SameSite=None',
    ]);

   
    
    // Отдаем простую HTML страницу
    const timestamp = new Date().toLocaleTimeString();
    res.send(`
        <!DOCTYPE html>
        <html>
        <head>
            <title>Простая страница с cookies</title>
            <meta charset="utf-8">
        </head>
        <body>
            <h1>🍪 Простая страница с cookies</h1>
            <p><strong>Время генерации страницы:</strong> ${timestamp}</p>
            <p>Откройте DevTools → Network tab и посмотрите на заголовки ответа</p>
            <p>Вы увидите Set-Cookie заголовки!</p>
            <p><strong>Примечание:</strong> Для правильного тестирования cookies используйте IP адрес вместо localhost</p>
            <p><strong>URL для тестирования:</strong> http://127.0.0.1:3000</p>
            
            <button onclick="testGet()">Тест GET запроса</button>
            <button onclick="testPost()">Тест POST запроса</button>
            <button onclick="readCookies()">Прочитать cookies через JavaScript</button>
            <button onclick="setClientCookie()">Установить cookie через JavaScript</button>
            <button onclick="forceRefresh()">Принудительное обновление</button>
            <div id="result"></div>
            
            <script>
                async function testGet() {
                    const response = await fetch('/api/test');
                    // const response = await fetch('/api/test?t=' + new Date().getTime());
                    const data = await response.json();
                    document.getElementById('result').innerHTML = 
                        '<h3>GET ответ:</h3><pre>' + JSON.stringify(data, null, 2) + '</pre>';
                }
                
                async function testPost() {
                    const response = await fetch('/api/test', {
                        method: 'POST',
                        headers: {
                            'Content-Type': 'application/json'
                        },
                        body: JSON.stringify({
                            message: 'Тестовые данные',
                            timestamp: new Date().toISOString()
                        })
                    });
                    const data = await response.json();
                    document.getElementById('result').innerHTML = 
                        '<h3>POST ответ:</h3><pre>' + JSON.stringify(data, null, 2) + '</pre>';
                }
                
                function readCookies() {
                    const allCookies = document.cookie;
                    const cookiesList = allCookies.split(';').map(cookie => cookie.trim());
                    
                    let result = '<h3>🍪 Cookies доступные через JavaScript:</h3>';
                    result += '<p><strong>Все cookies:</strong> ' + (allCookies || 'Нет cookies') + '</p>';
                    
                    if (cookiesList.length > 0 && cookiesList[0] !== '') {
                        result += '<h4>Отдельные cookies:</h4><ul>';
                        cookiesList.forEach(cookie => {
                            const [name, value] = cookie.split('=');
                            result += '<li><strong>' + name + ':</strong> ' + value + '</li>';
                        });
                        result += '</ul>';
                    }
                    
                    result += '<h4>🔒 HttpOnly cookies:</h4>';
                    result += '<p><em>HttpOnly cookies НЕ доступны через JavaScript!</em></p>';
                    result += '<p>Проверьте Network tab → Request Headers → Cookie, чтобы увидеть все cookies</p>';
                    
                    document.getElementById('result').innerHTML = result;
                }
                
                function setClientCookie() {
                    const name = prompt('Введите имя cookie:');
                    const value = prompt('Введите значение cookie:');
                    
                    if (name && value) {
                        // Устанавливаем cookie через JavaScript
                        document.cookie = name + '=' + value + '; path=/';
                        
                        document.getElementById('result').innerHTML = 
                            '<h3>✅ Cookie установлен!</h3>' +
                            '<p><strong>Имя:</strong> ' + name + '</p>' +
                            '<p><strong>Значение:</strong> ' + value + '</p>' +
                            '<p>Теперь нажмите "Прочитать cookies через JavaScript" чтобы увидеть новый cookie</p>';
                    }
                }
                
                function forceRefresh() {
                    // Принудительное обновление без кэша
                    window.location.reload(true);
                }
            </script>
        </body>
        </html>
    `);
});

// GET endpoint для демонстрации cookies
app.get('/api/test', (req, res) => {
    // Получаем cookies из заголовка запроса
    const cookies = req.headers.cookie || 'Нет cookies';

     // Кэширование на 5 секунд
     res.setHeader('Cache-Control', 'public, max-age=20');
    //  res.setHeader('Cache-Control', 'public, max-age=5, must-revalidate');
    
    res.json({
        message: 'GET: Cookies получены!',
        cookies: cookies,
        timestamp: new Date().toISOString()
    });
});

// POST endpoint для демонстрации cookies
app.post('/api/test', (req, res) => {
    // Получаем cookies из заголовка запроса
    const cookies = req.headers.cookie || 'Нет cookies';
    
    res.json({
        message: 'POST: Cookies получены!',
        cookies: cookies,
        body: req.body,
        timestamp: new Date().toISOString()
    });
});

// Запуск сервера
app.listen(PORT, HOST, () => {
    console.log(`Сервер запущен на http://${HOST}:${PORT}`);
    console.log(`Для тестирования cookies используйте: http://${HOST}:${PORT}`);
}); 