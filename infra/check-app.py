#!/usr/bin/env python3
import re
import sys
import urllib.error
import urllib.parse
import urllib.request
import uuid

sys.stdout.reconfigure(encoding='utf-8')


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, request, response, code, message, headers, url):
        return None


base = sys.argv[1].rstrip('/')
client = urllib.request.build_opener(NoRedirect())


def request(path, fields=None):
    body = urllib.parse.urlencode(fields).encode() if fields is not None else None
    try:
        response = client.open(base + path, data=body, timeout=10)
    except urllib.error.HTTPError as error:
        response = error
    with response:
        return response.code, response.headers, response.read().decode('utf-8')


def check(condition, message):
    if not condition:
        raise RuntimeError(message)


check(request('/healthz')[2].strip() == 'ok', 'Приложение не готово')
status, _, form = request('/requests/new')
check(status == 200 and form.count('<select') == 2, 'Не открылась форма с двумя списками')
title = 'Проверка ' + uuid.uuid4().hex[:8]
fields = dict(author='Проверка конвейера', title=title, description='<script>alert(1)</script>', category='Доступ', priority='Обычный')
status, headers, _ = request('/requests', fields)
path = headers.get('Location', '')
check(status == 303 and re.fullmatch(r'/requests/\d+', path), 'Не создана заявка')
try:
    status, _, card = request(path)
    check(status == 200 and title in card, 'Не открылась карточка')
    check('<script>alert(1)</script>' not in card and '&lt;script&gt;' in card, 'HTML не экранирован')
    check(title in request('/')[2], 'Заявка отсутствует в списке')
    fields['title'] = title + ' изменена'
    fields['priority'] = 'Высокий'
    check(request(path, fields)[0] == 303, 'Не изменена заявка')
    card = request(path)[2]
    check(fields['title'] in card and 'Высокий' in card, 'Изменения не сохранились')
    invalid = dict(fields, author='')
    check(request('/requests', invalid)[0] == 400, 'Принято пустое обязательное поле')
    invalid = dict(fields, category='invalid')
    check(request('/requests', invalid)[0] == 400, 'Принята недопустимая категория')
finally:
    # Удаляем только запись, созданную этим прогоном.
    check(request(path + '/delete', {})[0] == 303, 'Не удалена проверочная заявка')
check(request(path)[0] == 404, 'Удалённая заявка осталась доступна')
print('Проверки пройдены: форма, CRUD, валидация и экранирование HTML')
