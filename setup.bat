docker build -t ars_projekat:latest .
docker run -p 8000:8000 --name ars_projekat ars_projekat:latest
pause