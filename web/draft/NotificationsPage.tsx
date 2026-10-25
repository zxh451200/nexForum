// Notifications center page
export function NotificationsPage() {
  const [t] = useTranslation();
  
  return (
    <div className="container mx-auto p-4 max-w-2xl">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-3xl font-bold">{t("notifications.title")}</h1>
        <Button variant="outline">{t("notifications.mark_all_read")}</Button>
      </div>
      
      <div className="space-y-3">
        {/* Notification list */}
      </div>
    </div>
  );
}
