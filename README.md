cd /home/w3e100/Desktop/SEO-checker
docker compose up -d

cd /home/w3e100/Desktop/SEO-checker/django-app
source .venv/bin/activate
python manage.py migrate
python manage.py runserver 0.0.0.0:8000

cd /home/w3e100/Desktop/SEO-checker/go-service
go run .

cd /home/w3e100/Desktop/SEO-checker
docker compose down
