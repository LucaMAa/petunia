# Business, billing, and recommendations

## Data model

`internal/model/business.go` defines `business_profiles`, `business_locations`, `subscriptions`, `health_reminders`, `promotions`, `user_coupon_redemptions`, `business_leads`, `business_payments`, and `business_credit_purchases`. GORM AutoMigrate creates their foreign keys and indexes. `users.role` defaults to `PET_OWNER`; business signup creates `BUSINESS`. Pet records include vaccination, antiparasitic, food, grooming, and symptom fields.

PostgreSQL must have PostGIS installed and the database user must be allowed to enable the extension. Startup enables PostGIS and creates a GiST geography expression index for radius search.

## Verification and visibility

`POST /api/business/register` creates the user, legal profile, geocoded first location, and an active BASE subscription in one transaction. VAT numbers must include a country prefix such as `IT`; VIES performs the official VAT check. Provider outages leave the profile pending. Veterinarian categories also require manual review. Manual decisions are limited to IDs listed in `BUSINESS_ADMIN_IDS`, and manual approval cannot bypass a successful VAT check.

A location is discoverable only when the profile is `VERIFIED`, any required manual approval is complete, the location is active, and at least one active or trialing subscription has not expired. BASE permits one active promotion; PRO and ENTERPRISE receive the configured score boost. ENTERPRISE accounts can add and list multiple locations.

## Routes

- `GET /api/businesses/nearby?lat=...&lng=...&radius_km=15&category=...`
- `GET /api/recommendations/feed?lat=...&lng=...&radius_km=15&pet_id=...&symptom=...`
- `POST /api/business/locations` and `GET /api/business/locations`
- `POST /api/business/promotions`
- `POST /api/business/billing/checkout` for PRO or ENTERPRISE subscriptions
- `POST /api/business/billing/lead-credits` for prepaid lead credits
- `POST /api/business/connect/account-link` for Express onboarding
- `POST /api/businesses/:id/leads` atomically spends one prepaid credit
- `POST /api/businesses/:id/payment-intents` creates a Connect destination charge with platform fee
- `PATCH /api/businesses/:id/manual-approval` for configured administrators
- `POST /api/webhooks/stripe` accepts only Stripe-signed events

The recommendation score is proximity within the requested radius plus a tier boost and up to ten rating points. Cards are generated for health dates/reminders within 15 days, matching active retail promotion tags, grooming overdue by 60 days, and symptom queries with emergency or teleconsult availability. Pet lookup is restricted to the authenticated user's `pet_owners` relation.

## Configuration and Stripe

Set `GOOGLE_MAPS_API_KEY` for server-side geocoding. VIES is called directly and requires no API key. Configure the Stripe secret, webhook signing secret, public return URL, and Stripe Price IDs in `.env`; keep the secret values out of source control. The lead-credit Price must be priced per credit because the requested credit count is sent as Checkout quantity.

Register these webhook events: `checkout.session.completed`, `customer.subscription.created`, `customer.subscription.updated`, `customer.subscription.deleted`, and `payment_intent.succeeded`. Subscription state and period end are persisted and checked at query time, so canceled or expired accounts stop appearing without a cache invalidation job. Checkout-session IDs and payment-intent IDs make credit/payment reconciliation idempotent.

The Connect payment intent uses a destination transfer and `STRIPE_APPLICATION_FEE_BPS` (default 1000, capped at 3000). Set pricing, fee rates, admin IDs, and Stripe account capabilities to match the production business model before enabling live payments.