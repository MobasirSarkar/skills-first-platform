identity:     cd services/identity-service     && DATABASE_URL="postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:${POSTGRES_PORT}/${IDENTITY_DB}?sslmode=${POSTGRES_SSL_MODE}"     go run ./cmd/server
candidate:    cd services/candidate-service    && DATABASE_URL="postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:${POSTGRES_PORT}/${CANDIDATE_DB}?sslmode=${POSTGRES_SSL_MODE}"    go run ./cmd/server
assessment:   cd services/assessment-service   && DATABASE_URL="postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:${POSTGRES_PORT}/${ASSESSMENT_DB}?sslmode=${POSTGRES_SSL_MODE}"   go run ./cmd/server
scoring:      cd services/scoring-service      && DATABASE_URL="postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:${POSTGRES_PORT}/${SCORING_DB}?sslmode=${POSTGRES_SSL_MODE}"      go run ./cmd/server
recruiter:    cd services/recruiter-service    && DATABASE_URL="postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:${POSTGRES_PORT}/${RECRUITER_DB}?sslmode=${POSTGRES_SSL_MODE}"    go run ./cmd/server
notification: cd services/notification-service && DATABASE_URL="postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:${POSTGRES_PORT}/${NOTIFICATION_DB}?sslmode=${POSTGRES_SSL_MODE}" go run ./cmd/server
web:          cd apps/web   && pnpm dev
admin:        cd apps/admin && pnpm dev
