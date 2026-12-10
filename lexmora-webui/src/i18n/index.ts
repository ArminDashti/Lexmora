import { computed, ref, type ComputedRef, type Ref } from 'vue'

export type Locale = 'en' | 'fa'
export type MessageParams = Record<string, string | number>

const STORAGE_KEY = 'lexmora_locale'

const en: Record<string, string> = {
  'common.loading': 'Loading...',
  'common.saving': 'Saving...',
  'common.saved': 'Saved',
  'common.saveFailed': 'Save failed',
  'common.delete': 'Delete',
  'common.deleting': 'Deleting...',
  'common.type': 'Type',
  'common.model': 'Model',
  'common.input': 'Input',
  'common.result': 'Result',

  'nav.homeAria': 'Lexmora home',
  'nav.transform': 'Transform',
  'nav.history': 'History',
  'nav.quiz': 'Quiz',
  'nav.stats': 'Stats',
  'nav.settings': 'Settings',
  'nav.users': 'Users',
  'nav.logout': 'Logout',
  'nav.signIn': 'Sign in',
  'nav.collapseSidebar': 'Collapse sidebar',
  'nav.expandSidebar': 'Expand sidebar',

  'language.label': 'Language',

  'login.title': 'Sign in to continue',
  'login.username': 'Email or username',
  'login.password': 'Password',
  'login.submit': 'Sign in',
  'login.submitting': 'Signing in...',
  'login.failed': 'Login failed',
  'login.orContinue': 'or continue with',
  'login.google': 'Continue with Google',
  'login.microsoft': 'Continue with Microsoft',
  'login.noAccount': "Don't have an account?",
  'login.createAccount': 'Create account',
  'login.oauthFailed': 'Sign-in with that provider failed. Please try again.',

  'register.title': 'Create your account',
  'register.firstName': 'First name',
  'register.lastName': 'Last name',
  'register.email': 'Email',
  'register.password': 'Password',
  'register.confirmPassword': 'Confirm password',
  'register.passwordMismatch': 'Passwords do not match',
  'register.submit': 'Create account',
  'register.submitting': 'Creating account...',
  'register.failed': 'Registration failed',
  'register.hasAccount': 'Already have an account?',

  'authCallback.signingIn': 'Signing you in...',

  'transform.loadingOptions': 'Loading options...',
  'transform.operation': 'Operation',
  'transform.direction': 'Direction',
  'transform.mode': 'Mode',
  'transform.topic': 'Topic',
  'transform.style': 'Style',
  'transform.language': 'Language',
  'transform.instruction': 'Instruction',
  'transform.movieName': 'Movie name',
  'transform.moviePlaceholder': 'e.g. The Godfather',
  'transform.firstWord': 'First word / phrase',
  'transform.secondWord': 'Second word / phrase',
  'transform.paste': 'Paste',
  'transform.firstPlaceholder': 'e.g. ask',
  'transform.secondPlaceholder': 'e.g. request',
  'transform.inputText': 'Input text',
  'transform.inputPlaceholder':
    'Enter text to transform... (Enter to submit, Shift+Enter for newline)',
  'transform.submit': 'Transform',
  'transform.processing': 'Processing...',
  'transform.result': 'Result',
  'transform.copy': 'Copy',
  'transform.copied': 'Copied',
  'transform.copyFailed': 'Copy failed',
  'transform.clipboardUnavailable': 'Clipboard unavailable',
  'transform.clipboardNoAccess': 'Clipboard access is not available in this browser.',
  'transform.clipboardReadFailed':
    'Could not read from clipboard. Check browser permissions.',
  'transform.loadOptionsFailed': 'Failed to load options',
  'transform.failed': 'Transform failed',

  'operation.translate': 'Translate',
  'operation.simplify': 'Simplify',
  'operation.term': 'Term',
  'operation.refine': 'Refine',
  'operation.symptoms': 'Symptoms',
  'operation.compare': 'Compare',
  'operation.grammar': 'Grammar',

  'direction.english-persian': 'English-Persian',
  'direction.persian-english': 'Persian-English',
  'direction.english-english': 'English-English',
  'direction.persian-persian': 'Persian-Persian',

  'mode.general': 'General',
  'mode.movie': 'Movie',
  'mode.formal': 'Formal',
  'mode.music': 'Music',
  'mode.scientific': 'Scientific',

  'language.en': 'English',
  'language.fa': 'Persian',

  'history.type': 'Type',
  'history.allTypes': 'All types',
  'history.typesCount.one': '1 type',
  'history.typesCount.other': '{count} types',
  'history.from': 'From',
  'history.to': 'To',
  'history.clearFilters': 'Clear filters',
  'history.showResult': 'Show result',
  'history.hideResult': 'Hide result',
  'history.noHistory': 'No history yet',
  'history.datetime': 'DateTime',
  'history.pageInfo': 'Page {page} of {totalPages} · {total} entries',
  'history.previous': 'Previous',
  'history.next': 'Next',
  'history.loadFailed': 'Failed to load history',
  'history.deleteFailed': 'Delete failed',
  'history.confirmDeleteEntry': 'Delete this history entry?',
  'history.confirmDeleteMany.one': 'Delete 1 selected history entry?',
  'history.confirmDeleteMany.other': 'Delete {count} selected history entries?',
  'history.deletePartialFailed': 'Failed to delete {failed} of {total} entries',

  'historyType.simplify': 'Simplify',
  'historyType.en_fa': 'English-Persian',
  'historyType.fa_en': 'Persian-English',
  'historyType.term_en': 'Term English',
  'historyType.term_fa': 'Term Persian',
  'historyType.refine': 'Refine',
  'historyType.symptoms': 'Symptoms',
  'historyType.compare_en': 'Compare English',
  'historyType.compare_fa': 'Compare Persian',
  'historyType.grammar_en': 'Grammar English',
  'historyType.grammar_fa': 'Grammar Persian',

  'modal.details': 'History details',
  'modal.instruction': 'Instruction',

  'feedback.title': 'Feedback',
  'feedback.like': 'Like',
  'feedback.dislike': 'Dislike',
  'feedback.reactionFailed': 'Failed to save reaction',

  'quiz.title': 'Quiz',
  'quiz.countLabel': 'Number of questions',
  'quiz.countRange': 'Number of questions must be between {min} and {max}',
  'quiz.start': 'Start quiz',
  'quiz.starting': 'Starting...',
  'quiz.questionOf': 'Question {current} of {total}',
  'quiz.english': 'English',
  'quiz.persian': 'Persian',
  'quiz.answer': 'Answer',
  'quiz.finish': 'Finish',
  'quiz.next': 'Next',
  'quiz.complete': 'Quiz complete',
  'quiz.restart': 'Restart',
  'quiz.startFailed': 'Failed to start quiz',
  'quiz.deleteFailed': 'Failed to delete',

  'instructions.intro':
    'Open an instruction from Transform using the Instruction button for the current operation.',
  'instructions.back': 'Back to Transform',
  'instructions.loadFailed': 'Failed to load instruction',
  'instructions.save': 'Save',

  'stats.period': 'Period',
  'stats.total': 'Total',
  'stats.loadFailed': 'Failed to load stats',
  'stats.period.today': 'Today',
  'stats.period.yesterday': 'Yesterday',
  'stats.period.week': 'Week',
  'stats.period.month': 'Month',
  'stats.period.all_time': 'All time',
  'stats.cat.simplify': 'Simplify',
  'stats.cat.en_fa': 'English-Persian',
  'stats.cat.fa_en': 'Persian-English',
  'stats.cat.term': 'Term',
  'stats.cat.refine': 'Refine',
  'stats.cat.symptoms': 'Symptoms',
  'stats.cat.compare': 'Compare',
  'stats.cat.grammar': 'Grammar',

  'settings.title': 'Settings',
  'settings.sectionsLabel': 'Settings sections',
  'settings.subtitle': 'Choose the API provider and keys used for transforms.',
  'settings.generalTitle': 'General',
  'settings.generalDesc': 'Language and notification preferences.',
  'settings.apiTitle': 'API connection',
  'settings.apiDesc': 'Provider credentials and the model used for new transforms.',
  'settings.provider': 'API provider',
  'settings.openrouterToken': 'OpenRouter API token',
  'settings.model': 'Model',
  'settings.searchOpenRouter': 'Search OpenRouter models...',
  'settings.searchOpenCodeGo': 'Search OpenCode Go models...',
  'settings.selected': 'Selected:',
  'settings.none': 'none',
  'settings.searching': 'Searching...',
  'settings.creditsTitle': 'OpenRouter credits',
  'settings.creditsRemaining': 'Remaining:',
  'settings.creditsPurchasedUsed': 'Purchased {total} · Used {used}',
  'settings.keyUsage': 'Key usage {used}',
  'settings.keyLimitRemaining': '· Key limit remaining {remaining}',
  'settings.keyBalanceHint': '· Account balance needs an OpenRouter management key',
  'settings.saveTokenForCredits': 'Save an API token to see credits.',
  'settings.geminiKey': 'Gemini API key',
  'settings.openCodeGoKey': 'OpenCode Go API key',
  'settings.saveKeyForModels': 'Save the API key to load the model list.',
  'settings.notificationsTitle': 'Notifications',
  'settings.notifyLabel': 'Notify when a transform finishes',
  'settings.notifyDesc':
    'Uses the system notification when the API returns a result (helpful if you switch tabs while waiting).',
  'settings.notifyBlocked':
    'Notifications are blocked in the browser. Allow them in site settings.',
  'settings.notifyUnsupported': 'This browser does not support notifications.',
  'settings.saveSettings': 'Save settings',
  'settings.dangerTitle': 'Danger zone',
  'settings.dangerDesc':
    'Remove all rows from the history table. Instructions and settings are kept.',
  'settings.clearAll': 'Clear all history',
  'settings.clearing': 'Clearing...',
  'settings.confirmClearAll': 'Delete ALL history records? This cannot be undone.',
  'settings.clearedAll': 'All history records have been deleted.',
  'settings.loadFailed': 'Failed to load settings',
  'settings.loadCreditsFailed': 'Failed to load credits',
  'settings.clearFailed': 'Clear failed',

  'notify.finished': '{label} finished.',

  'api.unauthorized': 'Unauthorized',
  'api.requestFailed': 'Request failed',

  'users.title': 'Users',
  'users.subtitle': 'Manage accounts, roles and access.',
  'users.new': 'New user',
  'users.searchPlaceholder': 'Search by name or email...',
  'users.allRoles': 'All roles',
  'users.roleAdmin': 'Admin',
  'users.roleUser': 'User',
  'users.allStatuses': 'All statuses',
  'users.active': 'Active',
  'users.inactive': 'Inactive',
  'users.colUser': 'User',
  'users.colRole': 'Role',
  'users.colStatus': 'Status',
  'users.colCreated': 'Created',
  'users.colLastLogin': 'Last login',
  'users.colActions': 'Actions',
  'users.loginHistory': 'Login history',
  'users.noLogins': 'No sign-in attempts recorded.',
  'users.successful': 'Successful',
  'users.failed': 'Failed',
  'users.loginsCount': '{count} sign-ins',
  'users.you': 'You',
  'users.empty': 'No users found.',
  'users.never': 'Never',
  'users.loadFailed': 'Failed to load users',
  'users.create': 'Create user',
  'users.createUser': 'Create user',
  'users.edit': 'Edit user',
  'users.saveChanges': 'Save changes',
  'users.firstName': 'First name',
  'users.lastName': 'Last name',
  'users.email': 'Email',
  'users.password': 'Password',
  'users.newPassword': 'New password',
  'users.newPasswordHint': 'Leave blank to keep the current password.',
  'users.role': 'Role',
  'users.isActive': 'Active account',
  'users.cancel': 'Cancel',
  'users.creating': 'Creating...',
  'users.editAction': 'Edit',
  'users.resetPassword': 'Reset password',
  'users.deactivate': 'Deactivate',
  'users.activate': 'Activate',
  'users.confirmDeactivate': 'Deactivate this account? The user will not be able to sign in.',
  'users.confirmActivate': 'Activate this account?',
  'users.saveFailed': 'Save failed',
  'users.actionFailed': 'Action failed',
}

const fa: Record<string, string> = {
  'common.loading': 'در حال بارگذاری...',
  'common.saving': 'در حال ذخیره...',
  'common.saved': 'ذخیره شد',
  'common.saveFailed': 'ذخیره ناموفق بود',
  'common.delete': 'حذف',
  'common.deleting': 'در حال حذف...',
  'common.type': 'نوع',
  'common.model': 'مدل',
  'common.input': 'ورودی',
  'common.result': 'نتیجه',

  'nav.homeAria': 'صفحه اصلی Lexmora',
  'nav.transform': 'تبدیل',
  'nav.history': 'تاریخچه',
  'nav.quiz': 'آزمون',
  'nav.stats': 'آمار',
  'nav.settings': 'تنظیمات',
  'nav.users': 'کاربران',
  'nav.logout': 'خروج',
  'nav.signIn': 'ورود',
  'nav.collapseSidebar': 'جمع‌کردن منو',
  'nav.expandSidebar': 'بازکردن منو',

  'language.label': 'زبان',

  'login.title': 'برای ادامه وارد شوید',
  'login.username': 'ایمیل یا نام کاربری',
  'login.password': 'رمز عبور',
  'login.submit': 'ورود',
  'login.submitting': 'در حال ورود...',
  'login.failed': 'ورود ناموفق بود',
  'login.orContinue': 'یا ادامه با',
  'login.google': 'ادامه با گوگل',
  'login.microsoft': 'ادامه با مایکروسافت',
  'login.noAccount': 'حساب کاربری ندارید؟',
  'login.createAccount': 'ایجاد حساب',
  'login.oauthFailed': 'ورود با آن ارائه‌دهنده ناموفق بود. لطفاً دوباره تلاش کنید.',

  'register.title': 'حساب کاربری خود را ایجاد کنید',
  'register.firstName': 'نام',
  'register.lastName': 'نام خانوادگی',
  'register.email': 'ایمیل',
  'register.password': 'رمز عبور',
  'register.confirmPassword': 'تکرار رمز عبور',
  'register.passwordMismatch': 'رمزهای عبور یکسان نیستند',
  'register.submit': 'ایجاد حساب',
  'register.submitting': 'در حال ایجاد حساب...',
  'register.failed': 'ثبت‌نام ناموفق بود',
  'register.hasAccount': 'قبلاً حساب دارید؟',

  'authCallback.signingIn': 'در حال ورود...',

  'transform.loadingOptions': 'در حال بارگذاری گزینه‌ها...',
  'transform.operation': 'عملیات',
  'transform.direction': 'جهت',
  'transform.mode': 'حالت',
  'transform.topic': 'موضوع',
  'transform.style': 'سبک',
  'transform.language': 'زبان',
  'transform.instruction': 'دستورالعمل',
  'transform.movieName': 'نام فیلم',
  'transform.moviePlaceholder': 'مثلاً The Godfather',
  'transform.firstWord': 'واژه / عبارت اول',
  'transform.secondWord': 'واژه / عبارت دوم',
  'transform.paste': 'چسباندن',
  'transform.firstPlaceholder': 'مثلاً ask',
  'transform.secondPlaceholder': 'مثلاً request',
  'transform.inputText': 'متن ورودی',
  'transform.inputPlaceholder':
    'متن موردنظر را وارد کنید... (برای ارسال Enter، برای خط جدید Shift+Enter)',
  'transform.submit': 'تبدیل',
  'transform.processing': 'در حال پردازش...',
  'transform.result': 'نتیجه',
  'transform.copy': 'کپی',
  'transform.copied': 'کپی شد',
  'transform.copyFailed': 'کپی ناموفق بود',
  'transform.clipboardUnavailable': 'کلیپ‌بورد در دسترس نیست',
  'transform.clipboardNoAccess': 'دسترسی به کلیپ‌بورد در این مرورگر ممکن نیست.',
  'transform.clipboardReadFailed':
    'خواندن از کلیپ‌بورد ممکن نشد. مجوزهای مرورگر را بررسی کنید.',
  'transform.loadOptionsFailed': 'بارگذاری گزینه‌ها ناموفق بود',
  'transform.failed': 'تبدیل ناموفق بود',

  'operation.translate': 'ترجمه',
  'operation.simplify': 'ساده‌سازی',
  'operation.term': 'اصطلاح',
  'operation.refine': 'پالایش',
  'operation.symptoms': 'علائم',
  'operation.compare': 'مقایسه',
  'operation.grammar': 'دستور زبان',

  'direction.english-persian': 'انگلیسی–فارسی',
  'direction.persian-english': 'فارسی–انگلیسی',
  'direction.english-english': 'انگلیسی–انگلیسی',
  'direction.persian-persian': 'فارسی–فارسی',

  'mode.general': 'عمومی',
  'mode.movie': 'فیلم',
  'mode.formal': 'رسمی',
  'mode.music': 'موسیقی',
  'mode.scientific': 'علمی',

  'language.en': 'انگلیسی',
  'language.fa': 'فارسی',

  'history.type': 'نوع',
  'history.allTypes': 'همه نوع‌ها',
  'history.typesCount.one': '۱ نوع',
  'history.typesCount.other': '{count} نوع',
  'history.from': 'از',
  'history.to': 'تا',
  'history.clearFilters': 'پاک‌کردن فیلترها',
  'history.showResult': 'نمایش نتیجه',
  'history.hideResult': 'پنهان‌کردن نتیجه',
  'history.noHistory': 'هنوز تاریخچه‌ای نیست',
  'history.datetime': 'تاریخ و ساعت',
  'history.pageInfo': 'صفحه {page} از {totalPages} · {total} رکورد',
  'history.previous': 'قبلی',
  'history.next': 'بعدی',
  'history.loadFailed': 'بارگذاری تاریخچه ناموفق بود',
  'history.deleteFailed': 'حذف ناموفق بود',
  'history.confirmDeleteEntry': 'این رکورد تاریخچه حذف شود؟',
  'history.confirmDeleteMany.one': '۱ رکورد انتخاب‌شده تاریخچه حذف شود؟',
  'history.confirmDeleteMany.other': '{count} رکورد انتخاب‌شده تاریخچه حذف شود؟',
  'history.deletePartialFailed': 'حذف {failed} رکورد از {total} رکورد ناموفق بود',

  'historyType.simplify': 'ساده‌سازی',
  'historyType.en_fa': 'انگلیسی–فارسی',
  'historyType.fa_en': 'فارسی–انگلیسی',
  'historyType.term_en': 'اصطلاح انگلیسی',
  'historyType.term_fa': 'اصطلاح فارسی',
  'historyType.refine': 'پالایش',
  'historyType.symptoms': 'علائم',
  'historyType.compare_en': 'مقایسه انگلیسی',
  'historyType.compare_fa': 'مقایسه فارسی',
  'historyType.grammar_en': 'دستور زبان انگلیسی',
  'historyType.grammar_fa': 'دستور زبان فارسی',

  'modal.details': 'جزئیات تاریخچه',
  'modal.instruction': 'دستورالعمل',

  'feedback.title': 'بازخورد',
  'feedback.like': 'پسندیدن',
  'feedback.dislike': 'نپسندیدن',
  'feedback.reactionFailed': 'ذخیره واکنش ناموفق بود',

  'quiz.title': 'آزمون',
  'quiz.countLabel': 'تعداد سؤال‌ها',
  'quiz.countRange': 'تعداد سؤال‌ها باید بین {min} تا {max} باشد',
  'quiz.start': 'شروع آزمون',
  'quiz.starting': 'در حال شروع...',
  'quiz.questionOf': 'سؤال {current} از {total}',
  'quiz.english': 'انگلیسی',
  'quiz.persian': 'فارسی',
  'quiz.answer': 'پاسخ',
  'quiz.finish': 'پایان',
  'quiz.next': 'بعدی',
  'quiz.complete': 'آزمون تمام شد',
  'quiz.restart': 'شروع دوباره',
  'quiz.startFailed': 'شروع آزمون ناموفق بود',
  'quiz.deleteFailed': 'حذف ناموفق بود',

  'instructions.intro':
    'از صفحه تبدیل و دکمه دستورالعمل، دستورالعمل عملیات فعلی را باز کنید.',
  'instructions.back': 'بازگشت به تبدیل',
  'instructions.loadFailed': 'بارگذاری دستورالعمل ناموفق بود',
  'instructions.save': 'ذخیره',

  'stats.period': 'بازه',
  'stats.total': 'مجموع',
  'stats.loadFailed': 'بارگذاری آمار ناموفق بود',
  'stats.period.today': 'امروز',
  'stats.period.yesterday': 'دیروز',
  'stats.period.week': 'هفته',
  'stats.period.month': 'ماه',
  'stats.period.all_time': 'همه',
  'stats.cat.simplify': 'ساده‌سازی',
  'stats.cat.en_fa': 'انگلیسی–فارسی',
  'stats.cat.fa_en': 'فارسی–انگلیسی',
  'stats.cat.term': 'اصطلاح',
  'stats.cat.refine': 'پالایش',
  'stats.cat.symptoms': 'علائم',
  'stats.cat.compare': 'مقایسه',
  'stats.cat.grammar': 'دستور زبان',

  'settings.title': 'تنظیمات',
  'settings.sectionsLabel': 'بخش‌های تنظیمات',
  'settings.subtitle': 'ارائه‌دهنده API و کلیدهای مورد استفاده برای تبدیل‌ها را انتخاب کنید.',
  'settings.generalTitle': 'عمومی',
  'settings.generalDesc': 'تنظیمات زبان و اعلان‌ها.',
  'settings.apiTitle': 'اتصال API',
  'settings.apiDesc': 'اعتبارنامه ارائه‌دهنده و مدل مورد استفاده برای تبدیل‌های جدید.',
  'settings.provider': 'ارائه‌دهنده API',
  'settings.openrouterToken': 'توکن API اوپن‌روتر',
  'settings.model': 'مدل',
  'settings.searchOpenRouter': 'جستجوی مدل‌های OpenRouter...',
  'settings.searchOpenCodeGo': 'جستجوی مدل‌های OpenCode Go...',
  'settings.selected': 'انتخاب‌شده:',
  'settings.none': 'هیچ‌کدام',
  'settings.searching': 'در حال جستجو...',
  'settings.creditsTitle': 'اعتبار OpenRouter',
  'settings.creditsRemaining': 'باقیمانده:',
  'settings.creditsPurchasedUsed': 'خریداری‌شده {total} · مصرف‌شده {used}',
  'settings.keyUsage': 'مصرف کلید {used}',
  'settings.keyLimitRemaining': '· سقف باقی‌مانده کلید {remaining}',
  'settings.keyBalanceHint': '· برای دیدن موجودی حساب، کلید مدیریتی OpenRouter لازم است',
  'settings.saveTokenForCredits': 'برای دیدن اعتبار، یک توکن API ذخیره کنید.',
  'settings.geminiKey': 'کلید API ‏Gemini',
  'settings.openCodeGoKey': 'کلید API ‏OpenCode Go',
  'settings.saveKeyForModels': 'کلید API را ذخیره کنید تا فهرست مدل‌ها بارگذاری شود.',
  'settings.notificationsTitle': 'اعلان‌ها',
  'settings.notifyLabel': 'وقتی تبدیل تمام شد اعلان بده',
  'settings.notifyDesc':
    'وقتی API نتیجه را برگرداند، اعلان سیستم نمایش داده می‌شود (اگر در حین انتظار تب دیگری را باز کنید مفید است).',
  'settings.notifyBlocked': 'اعلان‌ها در مرورگر مسدود است. در تنظیمات سایت مجاز کنید.',
  'settings.notifyUnsupported': 'این مرورگر از اعلان‌ها پشتیبانی نمی‌کند.',
  'settings.saveSettings': 'ذخیره تنظیمات',
  'settings.dangerTitle': 'ناحیه خطر',
  'settings.dangerDesc':
    'همه رکوردهای جدول تاریخچه حذف می‌شود. دستورالعمل‌ها و تنظیمات باقی می‌مانند.',
  'settings.clearAll': 'پاک‌کردن همه تاریخچه',
  'settings.clearing': 'در حال پاک‌کردن...',
  'settings.confirmClearAll': 'همه رکوردهای تاریخچه حذف شود؟ این کار قابل بازگشت نیست.',
  'settings.clearedAll': 'همه رکوردهای تاریخچه حذف شدند.',
  'settings.loadFailed': 'بارگذاری تنظیمات ناموفق بود',
  'settings.loadCreditsFailed': 'بارگذاری اعتبار ناموفق بود',
  'settings.clearFailed': 'پاک‌کردن ناموفق بود',

  'notify.finished': '{label} تمام شد.',

  'api.unauthorized': 'دسترسی غیرمجاز',
  'api.requestFailed': 'درخواست ناموفق بود',

  'users.title': 'کاربران',
  'users.subtitle': 'مدیریت حساب‌ها، نقش‌ها و دسترسی.',
  'users.new': 'کاربر جدید',
  'users.searchPlaceholder': 'جستجو بر اساس نام یا ایمیل...',
  'users.allRoles': 'همه نقش‌ها',
  'users.roleAdmin': 'مدیر',
  'users.roleUser': 'کاربر',
  'users.allStatuses': 'همه وضعیت‌ها',
  'users.active': 'فعال',
  'users.inactive': 'غیرفعال',
  'users.colUser': 'کاربر',
  'users.colRole': 'نقش',
  'users.colStatus': 'وضعیت',
  'users.colCreated': 'ایجادشده',
  'users.colLastLogin': 'آخرین ورود',
  'users.colActions': 'عملیات',
  'users.loginHistory': 'تاریخچه ورودها',
  'users.noLogins': 'هنوز تلاشی برای ورود ثبت نشده است.',
  'users.successful': 'موفق',
  'users.failed': 'ناموفق',
  'users.loginsCount': '{count} ورود',
  'users.you': 'شما',
  'users.empty': 'کاربری یافت نشد.',
  'users.never': 'هرگز',
  'users.loadFailed': 'بارگذاری کاربران ناموفق بود',
  'users.create': 'ایجاد کاربر',
  'users.createUser': 'ایجاد کاربر',
  'users.edit': 'ویرایش کاربر',
  'users.saveChanges': 'ذخیره تغییرات',
  'users.firstName': 'نام',
  'users.lastName': 'نام خانوادگی',
  'users.email': 'ایمیل',
  'users.password': 'رمز عبور',
  'users.newPassword': 'رمز عبور جدید',
  'users.newPasswordHint': 'برای نگه‌داشتن رمز فعلی، خالی بگذارید.',
  'users.role': 'نقش',
  'users.isActive': 'حساب فعال',
  'users.cancel': 'انصراف',
  'users.creating': 'در حال ایجاد...',
  'users.editAction': 'ویرایش',
  'users.resetPassword': 'بازنشانی رمز',
  'users.deactivate': 'غیرفعال‌کردن',
  'users.activate': 'فعال‌کردن',
  'users.confirmDeactivate': 'این حساب غیرفعال شود؟ کاربر نمی‌تواند وارد شود.',
  'users.confirmActivate': 'این حساب فعال شود؟',
  'users.saveFailed': 'ذخیره ناموفق بود',
  'users.actionFailed': 'عملیات ناموفق بود',
}

const messages: Record<Locale, Record<string, string>> = { en, fa }

function detectLocale(): Locale {
  try {
    const stored = localStorage.getItem(STORAGE_KEY)
    if (stored === 'fa' || stored === 'en') return stored
  } catch {
    // storage unavailable (privacy mode) — fall through to browser language
  }
  const browser = typeof navigator !== 'undefined' ? navigator.language?.toLowerCase() : ''
  return browser.startsWith('fa') ? 'fa' : 'en'
}

const locale: Ref<Locale> = ref<Locale>(detectLocale())

function applyLocaleAttributes(value: Locale) {
  if (typeof document === 'undefined') return
  document.documentElement.lang = value
  document.documentElement.dir = value === 'fa' ? 'rtl' : 'ltr'
}

export function setLocale(value: Locale) {
  locale.value = value
  try {
    localStorage.setItem(STORAGE_KEY, value)
  } catch {
    // storage unavailable — locale still applies for this session
  }
  applyLocaleAttributes(value)
}

export function getLocale(): Locale {
  return locale.value
}

function formatNumber(value: number): string {
  return new Intl.NumberFormat(locale.value === 'fa' ? 'fa-IR' : 'en-US').format(value)
}

// Pluralization: when params.count is a number, `${key}.one` / `${key}.other` win over `key`.
export function t(key: string, params: MessageParams = {}, fallback?: string): string {
  let template: string | undefined
  if (typeof params.count === 'number') {
    const pluralKey = params.count === 1 ? `${key}.one` : `${key}.other`
    template = messages[locale.value][pluralKey] ?? messages.en[pluralKey]
  }
  template ??= messages[locale.value][key] ?? messages.en[key] ?? fallback ?? key
  return template.replace(/\{(\w+)\}/g, (match, name: string) => {
    const value = params[name]
    if (value === undefined) return match
    return typeof value === 'number' ? formatNumber(value) : value
  })
}

export function useI18n(): {
  locale: Ref<Locale>
  setLocale: typeof setLocale
  t: typeof t
  isRtl: ComputedRef<boolean>
} {
  return {
    locale,
    setLocale,
    t,
    isRtl: computed(() => locale.value === 'fa'),
  }
}

applyLocaleAttributes(locale.value)
