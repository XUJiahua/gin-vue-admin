FROM scratch
COPY ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY starterd /starterd
COPY LICENSE /usr/share/licenses/gin-vue-admin/LICENSE
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/starterd"]
