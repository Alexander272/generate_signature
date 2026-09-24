-- +goose Up
-- Переливка шаблона «Силур» в двухуровневую модель (блоки -> атомы) с переменными блоков
-- и схемой переменных шаблона для маппинга CSV.
UPDATE templates SET
    variables = '[
        {"key":"name","label":"ФИО","type":"text"},
        {"key":"position","label":"Должность","type":"text"},
        {"key":"email","label":"E-Mail","type":"email"},
        {"key":"workPhone","label":"Рабочий телефон","type":"phone"},
        {"key":"mobile","label":"Мобильный телефон","type":"phone"},
        {"key":"greeting","label":"Приветствие","type":"text","default":"С уважением,"},
        {"key":"website","label":"Сайт","type":"url","default":"https://sealur.ru/"},
        {"key":"logo","label":"Логотип","type":"image"},
        {"key":"accentColor","label":"Акцентный цвет","type":"color","default":"#042e60"},
        {"key":"bannerSrc","label":"Баннер","type":"image"},
        {"key":"bannerAlt","label":"Альт баннера","type":"text","default":"Силур"},
        {"key":"linksTitle","label":"Заголовок ссылок","type":"text","default":"Наши ресурсы"},
        {"key":"links","label":"Ссылки","type":"links"},
        {"key":"linksColumns","label":"Колонок ссылок","type":"number","default":2},
        {"key":"linksBg","label":"Фон ссылок","type":"color","default":"#f2f6ff"},
        {"key":"text1","label":"Текст 1","type":"textarea"},
        {"key":"text2","label":"Текст 2","type":"textarea"}
    ]'::jsonb,
    blocks = '{
      "blocks": [
        {
          "id": "b-header",
          "type": "header",
          "layout": { "type": "vertical", "gap": 0 },
          "config": { "align": "left" },
          "variables": { "bannerSrc": "", "bannerAlt": "Силур" },
          "cells": [
            {
              "atoms": [
                { "type": "banner", "value": "{{bannerSrc}}", "config": { "width": "full", "alt": "{{bannerAlt}}" } }
              ]
            }
          ],
          "conditions": [ { "var": "bannerSrc", "op": "not_empty" } ]
        },
        {
          "id": "b-contacts",
          "type": "contacts",
          "layout": { "type": "columns", "columns": 2, "gap": 0 },
          "config": {},
          "variables": {
            "name": "",
            "position": "",
            "email": "",
            "workPhone": "",
            "mobile": "",
            "greeting": "С уважением,",
            "website": "https://sealur.ru/",
            "logo": "",
            "accentColor": "#042e60"
          },
          "cells": [
            {
              "atoms": [
                { "type": "logo", "value": "{{logo}}", "config": { "width": 150, "alt": "sealur.ru", "align": "center", "href": "https://sealur.ru/" } }
              ],
              "borders": [ { "side": "right", "color": "#2f5581", "width": 3 } ],
              "padding": { "top": 0, "right": 20, "bottom": 0, "left": 0 },
              "width": 180
            },
            {
              "atoms": [
                { "type": "text", "value": "{{greeting}}", "config": {} },
                { "type": "name", "value": "{{name}}", "config": { "color": "{{accentColor}}", "weight": "bold" },
                  "conditions": [ { "var": "name", "op": "not_empty" } ] },
                { "type": "text", "value": "{{position}}", "config": {},
                  "conditions": [ { "var": "position", "op": "not_empty" } ] },
                { "type": "email", "value": "{{email}}",
                  "label": { "text": "E-Mail:", "bold": true, "color": "{{accentColor}}" }, "config": {},
                  "conditions": [ { "var": "email", "op": "not_empty" } ] },
                { "type": "phone", "value": "{{workPhone}}",
                  "label": { "text": "Тел.:", "bold": true, "color": "{{accentColor}}" }, "config": {},
                  "conditions": [ { "var": "workPhone", "op": "not_empty" } ] },
                { "type": "mobile", "value": "{{mobile}}",
                  "label": { "text": "Моб.тел.:", "bold": true, "color": "{{accentColor}}" }, "config": {},
                  "conditions": [ { "var": "mobile", "op": "not_empty" } ] },
                { "type": "website", "value": "{{website}}", "config": {},
                  "conditions": [ { "var": "website", "op": "not_empty" } ] }
              ],
              "padding": { "top": 0, "right": 0, "bottom": 0, "left": 30 }
            }
          ]
        },
        {
          "id": "b-links",
          "type": "links",
          "layout": { "type": "vertical", "gap": 4 },
          "config": {},
          "variables": {
            "linksTitle": "Наши ресурсы",
            "links": [ { "label": "www.sealur.ru", "link": "https://sealur.ru/" }, { "label": "Портал", "link": "https://portal.sealur.ru" } ],
            "linksColumns": 2,
            "accentColor": "#042e60",
            "linksBg": "#f2f6ff"
          },
          "cells": [
            {
              "atoms": [
                { "type": "text", "value": "{{linksTitle}}", "config": { "weight": "bold", "color": "{{accentColor}}" },
                  "conditions": [ { "var": "links", "op": "not_empty" } ] },
                { "type": "links", "value": "links",
                  "config": { "columns": "{{linksColumns}}", "color": "{{accentColor}}", "bgColor": "{{linksBg}}" },
                  "conditions": [ { "var": "links", "op": "not_empty" } ] }
              ]
            }
          ]
        },
        {
          "id": "b-disclaimer",
          "type": "disclaimer",
          "layout": { "type": "vertical", "gap": 0 },
          "config": {},
          "variables": {
            "text1": "В качестве оператора ЭДО мы используем систему «Диадок» (от СКБ «Контур»).",
            "text2": "Если вы пользуетесь ЭДО, вы можете выслать нам приглашение."
          },
          "cells": [
            {
              "atoms": [
                { "type": "disclaimer", "value": "{{text1}}", "config": {},
                  "conditions": [ { "var": "text1", "op": "not_empty" } ] },
                { "type": "disclaimer", "value": "{{text2}}", "config": {},
                  "conditions": [ { "var": "text2", "op": "not_empty" } ] }
              ]
            }
          ]
        }
      ]
    }'::jsonb
WHERE name = 'Силур (по умолчанию)';

-- +goose Down
-- Откат: очищаем переменные; структуру возвращаем к прежнему формату не требуется.
ALTER TABLE templates ALTER COLUMN variables SET DEFAULT '[]';
UPDATE templates SET variables = '[]'::jsonb WHERE name = 'Силур (по умолчанию)';