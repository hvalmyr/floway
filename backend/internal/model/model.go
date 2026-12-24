package model

import "time"

// Visible lets an admin hide a section from the public site (ListSections)
// without deleting it — its courses stay editable in the admin panel.
type CourseSection struct {
	ID          int64     `db:"id" json:"id"`
	Heading     string    `db:"heading" json:"heading"`
	Description string    `db:"description" json:"description"`
	Visible     bool      `db:"visible" json:"visible"`
	SortOrder   int       `db:"sort_order" json:"sortOrder"`
	CreatedAt   time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt   time.Time `db:"updated_at" json:"updatedAt"`
}

// Visible lets an admin hide a course from the public site — both the
// homepage listing and its own /courses/{slug} page (see CourseCatalogService).
//
// CoverImage/LessonCount/TimeLength/Price/DisplayStyle are the course's OWN
// card — splitting into CourseBlocks is optional (migration 00020), not
// mandatory the way it used to be. A course with zero CourseBlock rows
// renders as exactly one homepage card built from these fields
// (CourseCatalogService synthesizes a CourseBlock-shaped entry from them);
// a course with one or more CourseBlock rows renders one card per block
// instead, and these course-level fields go unused. Adding a second track to
// an already-simple course is then an explicit, visible act (creating a
// CourseBlock) instead of something every course was forced into from the
// start.
type Course struct {
	ID           int64                   `db:"id" json:"id"`
	SectionID    int64                   `db:"section_id" json:"sectionId"`
	Slug         string                  `db:"slug" json:"slug"`
	Name         string                  `db:"name" json:"name"`
	Description  string                  `db:"description" json:"description"`
	CoverImage   string                  `db:"cover_image" json:"coverImage"`
	LessonCount  string                  `db:"lesson_count" json:"lessonCount"`
	TimeLength   string                  `db:"time_length" json:"timeLength"`
	Price        string                  `db:"price" json:"price"`
	DisplayStyle CourseBlockDisplayStyle `db:"display_style" json:"displayStyle"`
	Visible      bool                    `db:"visible" json:"visible"`
	SortOrder    int                     `db:"sort_order" json:"sortOrder"`
	// SingleCard collapses a multi-block course into one homepage card built
	// from this course's own fields instead of one card per block — see
	// syntheticBlock() in course_catalog_service.go, which this flag reuses.
	SingleCard bool `db:"single_card" json:"singleCard"`
	// FAQTitle/FAQDescription are the heading and intro text shown above this
	// course's FAQ block (CourseFAQItem below) on its course page, right
	// after the apply form. FAQVisible toggles the whole block — title,
	// description and items — without deleting anything, same convention as
	// Visible above. Not to be confused with the global faq_items table
	// (model.FAQItem) rendered once on the homepage.
	FAQTitle       string `db:"faq_title" json:"faqTitle"`
	FAQDescription string `db:"faq_description" json:"faqDescription"`
	FAQVisible     bool   `db:"faq_visible" json:"faqVisible"`
	// CustomDisplayStyleID, when set, overrides DisplayStyle's fixed enum
	// with an admin-defined bg/text color pair (see CustomDisplayStyle) —
	// for one-off looks like a seasonal course the 6 standard combos don't
	// cover. ON DELETE SET NULL: deleting the custom style just falls the
	// course back to its DisplayStyle enum, not an error.
	CustomDisplayStyleID *int64    `db:"custom_display_style_id" json:"customDisplayStyleId,omitempty"`
	CreatedAt            time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt            time.Time `db:"updated_at" json:"updatedAt"`
}

type CourseBlockDisplayStyle string

const (
	DisplayStyleBlueBeige  CourseBlockDisplayStyle = "blue-beige"
	DisplayStyleBrownBeige CourseBlockDisplayStyle = "brown-beige"
	DisplayStyleBeigeBlue  CourseBlockDisplayStyle = "beige-blue"
	DisplayStyleBeigeBrown CourseBlockDisplayStyle = "beige-brown"
	DisplayStyleBlueBrown  CourseBlockDisplayStyle = "blue-brown"
	DisplayStyleBrownBlue  CourseBlockDisplayStyle = "brown-blue"
)

// CustomDisplayStyle is an admin-defined bg/text color pair, for courses
// that need a look outside the fixed CourseBlockDisplayStyle palette (e.g.
// a New Year or autumn seasonal course). BgColor/TextColor are "#rrggbb"
// hex strings. Referenced by Course/CourseBlock.CustomDisplayStyleID.
type CustomDisplayStyle struct {
	ID        int64     `db:"id" json:"id"`
	Name      string    `db:"name" json:"name"`
	BgColor   string    `db:"bg_color" json:"bgColor"`
	TextColor string    `db:"text_color" json:"textColor"`
	SortOrder int       `db:"sort_order" json:"sortOrder"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

// CourseBlock carries its own lesson list directly (via CourseBlockWithLessons
// below) — there's no separate "curriculum" level. lesson_count/time_length/
// price are free text ("7 занятий", "30 часов", "38 500 ₽" or even a
// "было/стало" discount narrative) rather than numbers, so the admin can
// phrase them however the site copy needs without any formatting logic.
// DisplayStyle picks the background/text color pair for this block's
// homepage card — chosen per block, not per course, since a multi-block
// course renders one card per block (see frontend CourseCard.vue). Visible
// lets an admin hide just this one block (its card on the homepage, and its
// badge/curriculum on the course page) without touching the rest of the course.
type CourseBlock struct {
	ID           int64                   `db:"id" json:"id"`
	CourseID     int64                   `db:"course_id" json:"courseId"`
	BlockName    string                  `db:"block_name" json:"blockName"`
	Description  string                  `db:"description" json:"description"`
	BlockCover   string                  `db:"block_cover" json:"blockCover"`
	LessonCount  string                  `db:"lesson_count" json:"lessonCount"`
	TimeLength   string                  `db:"time_length" json:"timeLength"`
	Price        string                  `db:"price" json:"price"`
	DisplayStyle CourseBlockDisplayStyle `db:"display_style" json:"displayStyle"`
	Visible      bool                    `db:"visible" json:"visible"`
	SortOrder    int                     `db:"sort_order" json:"sortOrder"`
	// See Course.CustomDisplayStyleID's doc comment — same override rule.
	CustomDisplayStyleID *int64    `db:"custom_display_style_id" json:"customDisplayStyleId,omitempty"`
	CreatedAt            time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt            time.Time `db:"updated_at" json:"updatedAt"`
}

// Lesson belongs to exactly one parent — CourseBlockID (a course split into
// blocks) or CourseID (a course with no blocks, editing its lessons
// directly) — never both, never neither (enforced by the
// lessons_exactly_one_parent CHECK constraint, migration 00023).
type Lesson struct {
	ID            int64     `db:"id" json:"id"`
	CourseBlockID *int64    `db:"course_block_id" json:"courseBlockId,omitempty"`
	CourseID      *int64    `db:"course_id" json:"courseId,omitempty"`
	Name          string    `db:"name" json:"name"`
	Description   string    `db:"description" json:"description"`
	SortOrder     int       `db:"sort_order" json:"sortOrder"`
	CreatedAt     time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt     time.Time `db:"updated_at" json:"updatedAt"`
}

// The types below are response-only aggregates assembled by
// CourseCatalogService (not stored directly) — BlockCount/Length are
// computed from len(...) rather than persisted columns, so they can never
// drift out of sync with the actual child rows.

type CourseBlockWithLessons struct {
	CourseBlock
	Lessons []Lesson `json:"lessons"`
}

// CourseWithBlocks is the public course-page shape (GET /api/v1/courses/{slug}/full).
type CourseWithBlocks struct {
	Course
	BlockCount int                      `json:"blockCount"`
	Blocks     []CourseBlockWithLessons `json:"blocks"`
	// FAQItems is this course's own Q&A list (see Course.FAQVisible/FAQTitle/
	// FAQDescription) — always populated regardless of FAQVisible, so an
	// admin previewing a hidden block doesn't need a separate endpoint; the
	// frontend is the one that gates rendering on FAQVisible.
	FAQItems []CourseFAQItem `json:"faqItems"`
}

// CourseFAQItem is one Q&A pair in a single course's FAQ block — scoped by
// CourseID, distinct from the global, homepage-only FAQItem above.
type CourseFAQItem struct {
	ID        int64     `db:"id" json:"id"`
	CourseID  int64     `db:"course_id" json:"courseId"`
	Question  string    `db:"question" json:"question"`
	Answer    string    `db:"answer" json:"answer"`
	SortOrder int       `db:"sort_order" json:"sortOrder"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

// PageFAQSettings is the title/description/visible flag for a FAQ block on a
// fixed, non-course page (masterclasses, gift certificate) — same fields as
// Course.FAQTitle/FAQDescription/FAQVisible, but keyed by a page identifier
// instead of a course id since these pages aren't rows in a table. Seeded by
// migration 00040, one row per valid page — never created/deleted through
// the API, only updated.
type PageFAQSettings struct {
	Page        string    `db:"page" json:"page"`
	Title       string    `db:"title" json:"title"`
	Description string    `db:"description" json:"description"`
	Visible     bool      `db:"visible" json:"visible"`
	UpdatedAt   time.Time `db:"updated_at" json:"updatedAt"`
}

// PageFAQItem is one Q&A pair in a page-scoped FAQ block — the
// non-course-scoped counterpart of CourseFAQItem above.
type PageFAQItem struct {
	ID        int64     `db:"id" json:"id"`
	Page      string    `db:"page" json:"page"`
	Question  string    `db:"question" json:"question"`
	Answer    string    `db:"answer" json:"answer"`
	SortOrder int       `db:"sort_order" json:"sortOrder"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

// PageFAQ is the public GET /api/v1/page-faq/{page} shape — settings and
// items in one response, always populated regardless of Visible; the
// frontend gates rendering on that flag itself (mirrors
// CourseWithBlocks.FAQItems).
type PageFAQ struct {
	PageFAQSettings
	Items []PageFAQItem `json:"items"`
}

// ThankYouPage is the editable content shown after a lead form submission
// (ApplyForm.vue), one row per LeadRequestType variant (course, masterclass,
// trial_lesson — see ThankYouPageVariants). Seeded by migration 00047, one
// row per valid variant — never created/deleted through the API, only
// updated (same convention as PageFAQSettings). The messenger icons and
// social-network links shown alongside this content are NOT stored here —
// they're the site's existing global contact channels (page_content
// contact_*_url keys) and social_links table; ShowMessengers/ShowSocialLinks
// only toggle whether that shared, already-editable content appears on this
// particular variant.
type ThankYouPage struct {
	Variant     string `db:"variant" json:"variant"`
	Title       string `db:"title" json:"title"`
	Subtitle    string `db:"subtitle" json:"subtitle"`
	Description string `db:"description" json:"description"`
	// HeroImage is the square photo shown alongside title/description in the
	// page's Hero.vue-style block (see pages/thank-you/[variant].vue) —
	// optional, falls back to UiMediaPlaceholder when empty.
	HeroImage       string    `db:"hero_image" json:"heroImage"`
	ShowMessengers  bool      `db:"show_messengers" json:"showMessengers"`
	ShowSocialLinks bool      `db:"show_social_links" json:"showSocialLinks"`
	ShowBlogLink    bool      `db:"show_blog_link" json:"showBlogLink"`
	BlogLinkText    string    `db:"blog_link_text" json:"blogLinkText"`
	BlogLinkURL     string    `db:"blog_link_url" json:"blogLinkUrl"`
	ShowCarousel    bool      `db:"show_carousel" json:"showCarousel"`
	ShowFAQ         bool      `db:"show_faq" json:"showFaq"`
	ShowCommunity   bool      `db:"show_community" json:"showCommunity"`
	CommunityText   string    `db:"community_text" json:"communityText"`
	CommunityURL    string    `db:"community_url" json:"communityUrl"`
	UpdatedAt       time.Time `db:"updated_at" json:"updatedAt"`
}

// ThankYouPagePhoto is one slide of a thank-you page variant's optional
// photo carousel (social proof — student work, studio photos).
type ThankYouPagePhoto struct {
	ID        int64     `db:"id" json:"id"`
	Variant   string    `db:"variant" json:"variant"`
	Image     string    `db:"image" json:"image"`
	SortOrder int       `db:"sort_order" json:"sortOrder"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

// ThankYouPageFAQItem is one Q&A pair in a thank-you page variant's optional
// mini-FAQ block.
type ThankYouPageFAQItem struct {
	ID        int64     `db:"id" json:"id"`
	Variant   string    `db:"variant" json:"variant"`
	Question  string    `db:"question" json:"question"`
	Answer    string    `db:"answer" json:"answer"`
	SortOrder int       `db:"sort_order" json:"sortOrder"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

// ThankYouPageFull is the public GET /api/v1/thank-you-pages/{variant}
// shape — settings, photos and FAQ items in one response, mirroring
// PageFAQ's settings+items combination above.
type ThankYouPageFull struct {
	ThankYouPage
	Photos   []ThankYouPagePhoto   `json:"photos"`
	FAQItems []ThankYouPageFAQItem `json:"faqItems"`
}

// CourseSummary is the homepage listing shape — blocks without lesson text,
// since the homepage only needs each course's first block's cover/lessonCount/
// timeLength (and blockName when there's more than one block).
type CourseSummary struct {
	Course
	BlockCount int           `json:"blockCount"`
	Blocks     []CourseBlock `json:"blocks"`
}

// CourseSectionWithCourses is the public homepage shape (GET /api/v1/course-sections/full).
type CourseSectionWithCourses struct {
	CourseSection
	Length  int             `json:"length"`
	Courses []CourseSummary `json:"courses"`
}

type MasterclassStatus string

const (
	MasterclassStatusActive   MasterclassStatus = "active"
	MasterclassStatusArchived MasterclassStatus = "archived"
)

type Masterclass struct {
	ID          int64  `db:"id" json:"id"`
	Slug        string `db:"slug" json:"slug"`
	Title       string `db:"title" json:"title"`
	Description string `db:"description" json:"description"`
	// Description2 is an optional second paragraph (e.g. a closing
	// call-to-action) — not every masterclass needs one.
	Description2 string `db:"description2" json:"description2"`
	EndingText   string `db:"ending_text" json:"endingText"`
	Duration     string `db:"duration" json:"duration"`
	// Price is free text (like CourseBlock.Price) — not every masterclass
	// has exactly one price ("3000₽", "3000₽ или 4500₽", "от 2500₽"), so a
	// fixed group/individual pair of numbers doesn't fit every case.
	Price      string            `db:"price" json:"price"`
	CoverImage string            `db:"cover_image" json:"coverImage"`
	Status     MasterclassStatus `db:"status" json:"status"`
	// CategoryID groups masterclasses into the public page's tabs (see
	// MasterclassCategory below). Nullable — ON DELETE SET NULL on the FK
	// means a deleted category never takes its masterclasses down with it.
	CategoryID *int64    `db:"category_id" json:"categoryId"`
	CreatedAt  time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt  time.Time `db:"updated_at" json:"updatedAt"`
}

// MasterclassCategory is an admin-managed tab on the public masterclasses
// page (e.g. "Основные", "Новогодние") — flat dictionary, same shape as
// ObjectType minus Visible (every category is its own tab; there's no
// hidden/draft state to filter out client-side).
type MasterclassCategory struct {
	ID        int64     `db:"id" json:"id"`
	Slug      string    `db:"slug" json:"slug"`
	Name      string    `db:"name" json:"name"`
	SortOrder int       `db:"sort_order" json:"sortOrder"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

type Teacher struct {
	ID          int64     `db:"id" json:"id"`
	Name        string    `db:"name" json:"name"`
	Photo       string    `db:"photo" json:"photo"`
	Description string    `db:"description" json:"description"`
	SortOrder   int       `db:"sort_order" json:"sortOrder"`
	CreatedAt   time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt   time.Time `db:"updated_at" json:"updatedAt"`
}

// GalleryPhoto is one slide of the homepage's vertical-photo carousel
// (between "Преимущества" and "О школе") — the decor site also reuses this
// table as its portfolio, tagging each photo with ObjectTypeID/Format so its
// portfolio page can filter (п. 6 ТЗ decor-site); both are nil/blank and
// unused for the school's own carousel photos.
type GalleryPhoto struct {
	ID           int64      `db:"id" json:"id"`
	Image        string     `db:"image" json:"image"`
	ObjectTypeID *int64     `db:"object_type_id" json:"objectTypeId,omitempty"`
	Format       LeadFormat `db:"format" json:"format,omitempty"`
	SortOrder    int        `db:"sort_order" json:"sortOrder"`
	CreatedAt    time.Time  `db:"created_at" json:"createdAt"`
	UpdatedAt    time.Time  `db:"updated_at" json:"updatedAt"`
}

// ObjectType is one entry in the decor site's shared dictionary of property
// types ("дом", "офис", "магазин", ...) — the single source LandingPage,
// Lead, and GalleryPhoto all point at (ObjectTypeID), so renaming or hiding
// a type updates the landing page, the lead form's dropdown, and the
// portfolio filter at once. Unused by the school (see п. 4.2 audit doc for
// why this isn't built on courses/course_sections).
type ObjectType struct {
	ID        int64     `db:"id" json:"id"`
	Slug      string    `db:"slug" json:"slug"`
	Name      string    `db:"name" json:"name"`
	Visible   bool      `db:"visible" json:"visible"`
	SortOrder int       `db:"sort_order" json:"sortOrder"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

// LandingPage is one admin-creatable/copyable/renameable/hideable/
// deletable page for a single ObjectType (п. 7.5 ТЗ decor-site) — e.g.
// "оформление дома". FAQTitle/FAQDescription/FAQVisible follow the same
// inline-fields-on-the-parent-row pattern Course already uses (see Course's
// doc comment) rather than a separate settings table like page_faq_settings,
// since that table's fixed CHECK (page IN (...)) doesn't fit a dynamically
// admin-created set of pages. Unused by the school.
type LandingPage struct {
	ID              int64     `db:"id" json:"id"`
	ObjectTypeID    int64     `db:"object_type_id" json:"objectTypeId"`
	Slug            string    `db:"slug" json:"slug"`
	H1              string    `db:"h1" json:"h1"`
	MetaTitle       string    `db:"meta_title" json:"metaTitle"`
	MetaDescription string    `db:"meta_description" json:"metaDescription"`
	FAQTitle        string    `db:"faq_title" json:"faqTitle"`
	FAQDescription  string    `db:"faq_description" json:"faqDescription"`
	FAQVisible      bool      `db:"faq_visible" json:"faqVisible"`
	Visible         bool      `db:"visible" json:"visible"`
	SortOrder       int       `db:"sort_order" json:"sortOrder"`
	CreatedAt       time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt       time.Time `db:"updated_at" json:"updatedAt"`
}

// LandingPageBlock is one repeatable image+text section within a landing
// page (photo example, format description) — same shape as CourseBlock
// minus the lesson_count/time_length/price fields, which don't apply here
// (the decor site never shows prices, see п. 6 ТЗ).
type LandingPageBlock struct {
	ID            int64     `db:"id" json:"id"`
	LandingPageID int64     `db:"landing_page_id" json:"landingPageId"`
	Image         string    `db:"image" json:"image"`
	Text          string    `db:"text" json:"text"`
	SortOrder     int       `db:"sort_order" json:"sortOrder"`
	CreatedAt     time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt     time.Time `db:"updated_at" json:"updatedAt"`
}

// LandingPageFAQItem is one Q&A pair in a single landing page's FAQ block —
// scoped by LandingPageID, same relationship CourseFAQItem has to Course.
type LandingPageFAQItem struct {
	ID            int64     `db:"id" json:"id"`
	LandingPageID int64     `db:"landing_page_id" json:"landingPageId"`
	Question      string    `db:"question" json:"question"`
	Answer        string    `db:"answer" json:"answer"`
	SortOrder     int       `db:"sort_order" json:"sortOrder"`
	CreatedAt     time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt     time.Time `db:"updated_at" json:"updatedAt"`
}

// LandingPageWithObjectType is the public homepage/nav shape (GET
// /api/v1/landing-pages, visible ones) — enough to render a link list
// without a second per-page object-type round trip.
type LandingPageWithObjectType struct {
	LandingPage
	ObjectType ObjectType `json:"objectType"`
}

// LandingPageWithDetail is the public single-page shape (GET
// /api/v1/landing-pages/{slug}/full): the page, its object type, its
// blocks, and its FAQ items — response-only, not stored directly (mirrors
// CourseWithBlocks).
type LandingPageWithDetail struct {
	LandingPage
	ObjectType ObjectType           `json:"objectType"`
	Blocks     []LandingPageBlock   `json:"blocks"`
	FAQItems   []LandingPageFAQItem `json:"faqItems"`
}

// GiftCertificateCarouselPhoto is one slide of the gift-certificates page's
// photo carousel, shown right after the hero block.
type GiftCertificateCarouselPhoto struct {
	ID        int64     `db:"id" json:"id"`
	Image     string    `db:"image" json:"image"`
	SortOrder int       `db:"sort_order" json:"sortOrder"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

// GiftCertificateKind is the admin-picked category for what a gift
// certificate is redeemable for. The specific value (amount/course title/
// masterclass title) is free text in GiftCertificate.Value — there's no
// dependency on the real courses/masterclasses tables, since a certificate
// can outlive the course it names or be issued for a not-yet-published one.
type GiftCertificateKind string

const (
	GiftCertificateKindAmount         GiftCertificateKind = "amount"
	GiftCertificateKindCourse         GiftCertificateKind = "course"
	GiftCertificateKindMasterclass    GiftCertificateKind = "masterclass"
	GiftCertificateKindAnyMasterclass GiftCertificateKind = "any_masterclass"
)

type GiftCertificateStatus string

const (
	GiftCertificateUnpaid    GiftCertificateStatus = "unpaid"
	GiftCertificatePaid      GiftCertificateStatus = "paid"
	GiftCertificateCompleted GiftCertificateStatus = "completed"
)

// GiftCertificate is one issued gift-certificate PDF, tracked so the admin
// panel can list what's been given out and re-download any of them. Number
// is auto-generated as #DDMMYYNN (creation date + a 2-digit same-day
// sequence) by GiftCertificateService.Create — never client-supplied.
// IssuedAt is the date printed on the certificate, admin-picked (defaults to
// today) and so may differ from the date in Number.
type GiftCertificate struct {
	ID        int64                 `db:"id" json:"id"`
	Number    string                `db:"number" json:"number"`
	IssuedAt  time.Time             `db:"issued_at" json:"issuedAt"`
	Kind      GiftCertificateKind   `db:"kind" json:"kind"`
	Value     string                `db:"value" json:"value"`
	Recipient string                `db:"recipient" json:"recipient"`
	Status    GiftCertificateStatus `db:"status" json:"status"`
	FontScale int                   `db:"font_scale" json:"fontScale"`
	Layout    GiftCertificateLayout `db:"layout" json:"layout"`
	CreatedAt time.Time             `db:"created_at" json:"createdAt"`
}

// NotificationEmail is one recipient address for new-lead email
// notifications (see internal/notify.EmailNotifier).
type NotificationEmail struct {
	ID        int64     `db:"id" json:"id"`
	Email     string    `db:"email" json:"email"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}

type BlogPostStatus string

const (
	BlogPostStatusDraft     BlogPostStatus = "draft"
	BlogPostStatusPublished BlogPostStatus = "published"
)

type BlogPost struct {
	ID    int64  `db:"id" json:"id"`
	Slug  string `db:"slug" json:"slug"`
	Title string `db:"title" json:"title"`
	// MetaTitle/MetaDescription are the <title>/meta-description shown in
	// search results — distinct from Title (the on-page H1), since a good
	// SEO title and a good on-page heading often read differently. Both
	// fall back to Title/blank when empty (see the frontend's blog detail
	// page), so they're optional rather than required on the model/DB side.
	MetaTitle       string `db:"meta_title" json:"metaTitle"`
	MetaDescription string `db:"meta_description" json:"metaDescription"`
	CoverImage      string `db:"cover_image" json:"coverImage"`
	// DisplayStyle is the same 4-value background/text color pair as
	// Course/CourseBlock.DisplayStyle (see CourseBlockDisplayStyle) — reused
	// here rather than a separate blog-only palette, applied to each card on
	// the /blog listing.
	DisplayStyle CourseBlockDisplayStyle `db:"display_style" json:"displayStyle"`
	Category     string                  `db:"category" json:"category"`
	Tags         []string                `db:"tags" json:"tags"`
	Author       string                  `db:"author" json:"author"`
	PublishedAt  *time.Time              `db:"published_at" json:"publishedAt,omitempty"`
	Content      string                  `db:"content" json:"content"`
	Status       BlogPostStatus          `db:"status" json:"status"`
	CreatedAt    time.Time               `db:"created_at" json:"createdAt"`
	UpdatedAt    time.Time               `db:"updated_at" json:"updatedAt"`
}

type ContactMethod string

const (
	ContactMethodCall     ContactMethod = "call"
	ContactMethodTelegram ContactMethod = "telegram"
	ContactMethodWhatsapp ContactMethod = "whatsapp"
	ContactMethodMax      ContactMethod = "max"
)

type LeadSource string

const (
	LeadSourceReferral LeadSource = "referral"
	LeadSourceAds      LeadSource = "ads"
	LeadSourceInternet LeadSource = "internet"
	LeadSourceSocial   LeadSource = "social"
	LeadSourceMaps     LeadSource = "maps"
)

// SocialNetwork is only meaningful when Source is LeadSourceSocial — which
// platform the lead found the school through. SocialNetworkInstagram is
// labeled on the frontend as a disclaimer-safe generic name ("Запрещённая
// соц. сеть") rather than "Instagram" itself, since Meta is recognized as
// extremist and banned in Russia — same convention as socialLinks in
// contact-info.ts.
type SocialNetwork string

const (
	SocialNetworkTelegram  SocialNetwork = "telegram"
	SocialNetworkVK        SocialNetwork = "vk"
	SocialNetworkPinterest SocialNetwork = "pinterest"
	SocialNetworkInstagram SocialNetwork = "instagram"
	SocialNetworkYoutube   SocialNetwork = "youtube"
)

type LeadRequestType string

const (
	LeadRequestTypeCourse          LeadRequestType = "course"
	LeadRequestTypeMasterclass     LeadRequestType = "masterclass"
	LeadRequestTypeTrialLesson     LeadRequestType = "trial_lesson"
	LeadRequestTypeGiftCertificate LeadRequestType = "gift_certificate"
	// LeadRequestTypeDecor is the decor site's only request type — it has no
	// courses/masterclasses/gift certificates, just one service (see
	// ObjectTypeID/Format below for what the visitor actually asked for).
	LeadRequestTypeDecor LeadRequestType = "decor"
)

// LeadFormat is the decor site's "на сезон / на праздник" choice — blank for
// every school lead (RequestType course/masterclass/trial_lesson/
// gift_certificate never sets it).
type LeadFormat string

const (
	LeadFormatSeason LeadFormat = "season"
	LeadFormatEvent  LeadFormat = "event"
)

type LeadStatus string

const (
	LeadStatusNew           LeadStatus = "new"
	LeadStatusInProgress    LeadStatus = "in_progress"
	LeadStatusWaitingClient LeadStatus = "waiting_client"
	LeadStatusBooked        LeadStatus = "booked"
	LeadStatusPostponed     LeadStatus = "postponed"
	LeadStatusClosedWon     LeadStatus = "closed_won"
	LeadStatusClosedLost    LeadStatus = "closed_lost"
)

type Lead struct {
	ID            int64           `db:"id" json:"id"`
	Name          string          `db:"name" json:"name"`
	Phone         string          `db:"phone" json:"phone"`
	Email         string          `db:"email" json:"email"`
	ContactMethod ContactMethod   `db:"contact_method" json:"contactMethod"`
	Source        LeadSource      `db:"source" json:"source"`
	RequestType   LeadRequestType `db:"request_type" json:"requestType"`
	RelatedID     *int64          `db:"related_id" json:"relatedId,omitempty"`
	// The course/masterclass slug the visitor was looking at when they
	// submitted — sent straight from the frontend page, not looked up via
	// RelatedID, so the admin panel can show it without a join. Blank for
	// trial_lesson leads (no specific entity to name).
	RelatedSlug string `db:"related_slug" json:"relatedSlug"`
	// RelatedName is the resolved course/masterclass title for RelatedSlug
	// — not a real column (db:"-"), populated only by the enriched list
	// queries (LeadRepository.ListWithClient/ListByClientID) via a join,
	// since that's the only place a human-readable name is actually
	// needed. Empty when RelatedSlug is blank or the course/masterclass
	// was since deleted/renamed — callers should fall back to RelatedSlug.
	RelatedName string     `db:"-" json:"relatedName,omitempty"`
	Status      LeadStatus `db:"status" json:"status"`
	CreatedAt   time.Time  `db:"created_at" json:"createdAt"`
	// ClientID points at the deduped client profile this submission belongs
	// to (see ClientRepository.FindByPhoneOrEmail) — Name/Phone/Email above
	// stay an untouched historical snapshot of what was submitted this one
	// time, distinct from the client's current-best-known contact info.
	ClientID int64 `db:"client_id" json:"clientId"`
	// NeedsStatusReview is set on leads auto-migrated from the old 3-value
	// status enum (old "closed" -> closed_won, see migration 00031) and
	// cleared the moment someone explicitly picks a status for the lead.
	NeedsStatusReview bool `db:"needs_status_review" json:"needsStatusReview"`
	// ObjectTypeID/Format are decor-site-only (see LeadRequestTypeDecor) —
	// nil/blank for every school lead. ON DELETE SET NULL (migration 00059):
	// removing an object type from the dictionary later must not make old
	// leads referencing it un-deletable/un-listable.
	ObjectTypeID *int64     `db:"object_type_id" json:"objectTypeId,omitempty"`
	Format       LeadFormat `db:"format" json:"format,omitempty"`
	// SocialNetwork is blank unless Source is LeadSourceSocial.
	SocialNetwork SocialNetwork `db:"social_network" json:"socialNetwork,omitempty"`
	// UTM*/YClid are ad-tracking params carried straight from the landing
	// page's query string into the lead (п. 9 ТЗ decor-site) — free text,
	// never validated against a fixed set, since campaign/content/term names
	// are the advertiser's own choice, not this app's.
	UTMSource   string `db:"utm_source" json:"utmSource,omitempty"`
	UTMMedium   string `db:"utm_medium" json:"utmMedium,omitempty"`
	UTMCampaign string `db:"utm_campaign" json:"utmCampaign,omitempty"`
	UTMContent  string `db:"utm_content" json:"utmContent,omitempty"`
	UTMTerm     string `db:"utm_term" json:"utmTerm,omitempty"`
	YClid       string `db:"yclid" json:"yclid,omitempty"`
}

// Client is the deduped customer profile a Lead attaches to — see
// LeadService.Create for the phone/email matching that decides whether a
// new submission joins an existing Client or creates a new one.
type Client struct {
	ID    int64  `db:"id" json:"id"`
	Name  string `db:"name" json:"name"`
	Phone string `db:"phone" json:"phone"`
	// PhoneNormalized is digits-only (RU "8" dialing prefix folded to "7")
	// — the matching key used by FindByPhoneOrEmail. Not exposed over JSON;
	// Phone above is what the UI shows.
	PhoneNormalized string    `db:"phone_normalized" json:"-"`
	Email           string    `db:"email" json:"email"`
	CreatedAt       time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt       time.Time `db:"updated_at" json:"updatedAt"`
}

// TagType selects which of the two independent tag tables a Tag belongs
// to. The two are never mixed — see migration 00032.
type TagType string

const (
	TagTypeProduct    TagType = "product"
	TagTypeClientType TagType = "client_type"
)

type Tag struct {
	ID   int64  `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
	// Color is a "#rrggbb" hex string — defaults to a neutral gray
	// (migration 00035) until explicitly set via TagService.SetColor.
	Color string `db:"color" json:"color"`
}

// ClientComment has no author field by design — single-admin system, no
// one to attribute a comment to.
type ClientComment struct {
	ID        int64     `db:"id" json:"id"`
	ClientID  int64     `db:"client_id" json:"clientId"`
	Text      string    `db:"text" json:"text"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}

// Reminder is a "contact this client again by RemindAt" flag. RemindAt is
// date-granularity (not a timestamp) — "N days from now" and a "due today"
// badge don't need time-of-day precision, and this sidesteps timezone
// complexity entirely.
type Reminder struct {
	ID          int64      `db:"id" json:"id"`
	ClientID    int64      `db:"client_id" json:"clientId"`
	RemindAt    time.Time  `db:"remind_at" json:"remindAt"`
	Note        string     `db:"note" json:"note"`
	CompletedAt *time.Time `db:"completed_at" json:"completedAt,omitempty"`
	CreatedAt   time.Time  `db:"created_at" json:"createdAt"`
}

// LeadListItem is what GET /leads returns: a Lead enriched with everything
// its list-page card needs in one response, so the frontend never has to
// N+1 across /clients, /tags, /comments per row.
type LeadListItem struct {
	Lead
	Client            Client     `json:"client"`
	ProductTags       []Tag      `json:"productTags"`
	ClientTypeTags    []Tag      `json:"clientTypeTags"`
	LatestCommentText string     `json:"latestCommentText,omitempty"`
	LatestCommentAt   *time.Time `json:"latestCommentAt,omitempty"`
	NextReminderAt    *time.Time `json:"nextReminderAt,omitempty"`
}

// ClientDetail backs the client detail page in one round trip.
type ClientDetail struct {
	Client
	Requests       []Lead          `json:"requests"`
	Comments       []ClientComment `json:"comments"`
	ProductTags    []Tag           `json:"productTags"`
	ClientTypeTags []Tag           `json:"clientTypeTags"`
	Reminders      []Reminder      `json:"reminders"`
}

// ClientListItem is what GET /clients returns: a Client enriched with
// everything the client-list-page card needs (both tag lists, and a
// summary of their most recent activity) in one response.
type ClientListItem struct {
	Client
	ProductTags     []Tag      `json:"productTags"`
	ClientTypeTags  []Tag      `json:"clientTypeTags"`
	RequestCount    int        `json:"requestCount"`
	LatestStatus    LeadStatus `json:"latestStatus,omitempty"`
	LatestRequestAt *time.Time `json:"latestRequestAt,omitempty"`
	LatestCommentAt *time.Time `json:"latestCommentAt,omitempty"`
}

type FAQItem struct {
	ID        int64     `db:"id" json:"id"`
	Question  string    `db:"question" json:"question"`
	Answer    string    `db:"answer" json:"answer"`
	SortOrder int       `db:"sort_order" json:"sortOrder"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

type PageContent struct {
	Key       string    `db:"key" json:"key"`
	Label     string    `db:"label" json:"label"`
	Value     string    `db:"value" json:"value"`
	Type      string    `db:"type" json:"type"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

// Icon is an admin-uploaded SVG, usable anywhere a "built-in" icon key
// (FEATURE_ICONS on the frontend) is accepted — see the icons table's
// migration comment for the "icon:<id>" value convention that references
// one of these. `SVG` is already sanitized (see IconService.Create) by the
// time it reaches this struct — every reader may safely render it with
// v-html.
type Icon struct {
	ID        int64     `db:"id" json:"id"`
	Name      string    `db:"name" json:"name"`
	SVG       string    `db:"svg" json:"svg"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}

type Feature struct {
	ID   int64  `db:"id" json:"id"`
	Page string `db:"page" json:"page"`
	// Either a bare FEATURE_ICONS key (e.g. "gift") or "icon:<id>"
	// referencing an uploaded Icon — see that type's doc comment.
	Icon        string    `db:"icon" json:"icon"`
	Title       string    `db:"title" json:"title"`
	Description string    `db:"description" json:"description"`
	SortOrder   int       `db:"sort_order" json:"sortOrder"`
	CreatedAt   time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt   time.Time `db:"updated_at" json:"updatedAt"`
}

type AboutItem struct {
	ID          int64     `db:"id" json:"id"`
	Badge       string    `db:"badge" json:"badge"`
	Description string    `db:"description" json:"description"`
	SortOrder   int       `db:"sort_order" json:"sortOrder"`
	CreatedAt   time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt   time.Time `db:"updated_at" json:"updatedAt"`
}

type SocialLink struct {
	ID    int64  `db:"id" json:"id"`
	Label string `db:"label" json:"label"`
	Href  string `db:"href" json:"href"`
	// Legally required disclaimer text for some platforms in Russia (e.g.
	// Meta-owned apps) — empty when none applies.
	Disclaimer string    `db:"disclaimer" json:"disclaimer"`
	SortOrder  int       `db:"sort_order" json:"sortOrder"`
	CreatedAt  time.Time `db:"created_at" json:"createdAt"`
	UpdatedAt  time.Time `db:"updated_at" json:"updatedAt"`
}

// ExportFile is one object from Garage/S3 storage, bundled whole into a
// content export so "download the export" is a real, self-contained backup
// instead of a DB dump full of /uploads/<key> paths that resolve to nothing
// once restored somewhere else. Data round-trips through JSON as base64
// ([]byte's default encoding) — simple over efficient, since this travels as
// one JSON document already (see ContentExportService).
type ExportFile struct {
	Key         string `json:"key"`
	ContentType string `json:"contentType"`
	Data        []byte `json:"data"`
}

// SiteContent is a full snapshot of every admin-managed content entity —
// everything except accounts (AdminUser) and customer inquiries (Lead),
// which aren't "site content" — plus every file in object storage (Files).
// Used by ContentExportService for backup/restore and for moving content
// between environments.
type SiteContent struct {
	Version              int                   `json:"version"`
	ExportedAt           time.Time             `json:"exportedAt"`
	CourseSections       []CourseSection       `json:"courseSections"`
	CustomDisplayStyles  []CustomDisplayStyle  `json:"customDisplayStyles"`
	Courses              []Course              `json:"courses"`
	CourseBlocks         []CourseBlock         `json:"courseBlocks"`
	Lessons              []Lesson              `json:"lessons"`
	CourseFAQItems       []CourseFAQItem       `json:"courseFaqItems"`
	ObjectTypes          []ObjectType          `json:"objectTypes"`
	LandingPages         []LandingPage         `json:"landingPages"`
	LandingPageBlocks    []LandingPageBlock    `json:"landingPageBlocks"`
	LandingPageFAQItems  []LandingPageFAQItem  `json:"landingPageFaqItems"`
	PageFAQSettings      []PageFAQSettings     `json:"pageFaqSettings"`
	PageFAQItems         []PageFAQItem         `json:"pageFaqItems"`
	Masterclasses        []Masterclass         `json:"masterclasses"`
	Teachers             []Teacher             `json:"teachers"`
	GalleryPhotos        []GalleryPhoto        `json:"galleryPhotos"`
	BlogPosts            []BlogPost            `json:"blogPosts"`
	FAQItems             []FAQItem             `json:"faqItems"`
	Features             []Feature             `json:"features"`
	AboutItems           []AboutItem           `json:"aboutItems"`
	SocialLinks          []SocialLink          `json:"socialLinks"`
	PageContent          []PageContent         `json:"pageContent"`
	ThankYouPages        []ThankYouPage        `json:"thankYouPages"`
	ThankYouPagePhotos   []ThankYouPagePhoto   `json:"thankYouPagePhotos"`
	ThankYouPageFAQItems []ThankYouPageFAQItem `json:"thankYouPageFaqItems"`
	Files                []ExportFile          `json:"files"`
}

type AdminUser struct {
	ID           int64     `db:"id" json:"id"`
	Login        string    `db:"login" json:"login"`
	PasswordHash string    `db:"password_hash" json:"-"`
	TokenVersion int       `db:"token_version" json:"-"`
	CreatedAt    time.Time `db:"created_at" json:"createdAt"`
}

// HomeSection is one of the reorderable/hideable blocks of the homepage
// below the Hero (Hero itself is always shown, first, and isn't part of
// this list — see pages/index.vue on the frontend). Rows are seeded by
// migration 00063 with a fixed Key per block; Key is never created or
// deleted through the API, only reordered/hidden via Update.
type HomeSection struct {
	ID        int64     `db:"id" json:"id"`
	Key       string    `db:"key" json:"key"`
	Visible   bool      `db:"visible" json:"visible"`
	SortOrder int       `db:"sort_order" json:"sortOrder"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}

// SiteButton is one of the site's static, standalone CTA buttons (the ones
// with a fixed destination, not a per-item link like a course card's "go to
// course" or a form's submit button) — text, style and target URL are all
// admin-editable. Rows are seeded by migration 00064 with a fixed Key per
// button; Key is never created or deleted through the API, only updated.
type SiteButton struct {
	Key string `db:"key" json:"key"`
	// Admin-facing description of where this button appears (e.g. "Главная — Hero — «Курсы»").
	Label string `db:"label" json:"label"`
	Text  string `db:"text" json:"text"`
	// One of UiButton.vue's variants: "primary" or "outline".
	Variant   string    `db:"variant" json:"variant"`
	URL       string    `db:"url" json:"url"`
	UpdatedAt time.Time `db:"updated_at" json:"updatedAt"`
}
