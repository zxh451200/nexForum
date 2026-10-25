// Category management admin page
export function CategoriesAdminPage() {
  const [t] = useTranslation();
  
  return (
    <div className="container mx-auto p-4">
      <h1 className="text-3xl font-bold mb-6">{t("categories.manage")}</h1>
      
      <Button className="mb-4">{t("categories.create_category")}</Button>
      
      <div className="space-y-2">
        {/* Category list */}
      </div>
    </div>
  );
}
