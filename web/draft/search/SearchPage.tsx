// Full search page with advanced filtering
export function SearchPage() {
  const [t] = useTranslation();
  
  return (
    <div className="container mx-auto p-4">
      <h1 className="text-3xl font-bold mb-6">{t("common.search")}</h1>
      
      <Card className="mb-6">
        <CardContent className="p-6">
          <div className="flex gap-2 mb-4">
            <Input placeholder={t("forum.search_placeholder")} />
            <Button>{t("common.search")}</Button>
          </div>
          
          <div className="grid grid-cols-1 md:grid-cols-4 gap-4 text-sm">
            <Select defaultValue="all">
              <SelectTrigger><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="all">{t("all")}</SelectItem>
                <SelectItem value="topics">{t("forum.topics")}</SelectItem>
                <SelectItem value="posts">{t("posts")}</SelectItem>
                <SelectItem value="users">{t("users")}</SelectItem>
              </SelectContent>
            </Select>
            
            <Select defaultValue="latest">
              <SelectTrigger><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="latest">{t("latest")}</SelectItem>
                <SelectItem value="popular">{t("popular")}</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
