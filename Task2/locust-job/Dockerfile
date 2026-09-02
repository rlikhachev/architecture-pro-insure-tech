FROM python:3.11-alpine
RUN pip install --no-cache-dir locust
COPY locustfile.py /mnt/locustfile.py
ENTRYPOINT ["locust", "-f", "/mnt/locustfile.py", "--headless", "--host", "http://scaletestapp.default.svc.cluster.local:8080"]
